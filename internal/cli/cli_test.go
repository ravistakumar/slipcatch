package cli

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/runner"
)

func run(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = Main(args, Env{Stdout: &out, Stderr: &errb})
	return code, out.String(), errb.String()
}

func lastLine(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return lines[len(lines)-1]
}

func readRecords(t *testing.T, path string) []runner.Record {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []runner.Record
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var r runner.Record
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			t.Fatalf("bad line in runs.jsonl: %v", err)
		}
		out = append(out, r)
	}
	return out
}

// TestBuildVersion: a build that -ldflags did not name reports what Go stamped, without the v, in
// the form scripts/e2e.sh and the Action's log expect: a digit first, then letters, digits, dots,
// plus and minus signs.
func TestBuildVersion(t *testing.T) {
	for stamped, want := range map[string]string{
		"v0.1.0":                             "0.1.0",
		"v0.1.0-rc.1":                        "0.1.0-rc.1",
		"v0.0.0-20261219154311-f28bfdc892ce": "0.0.0-20261219154311-f28bfdc892ce",
		"v0.1.1-0.20270102030405-0123456789ab+dirty": "0.1.1-0.20270102030405-0123456789ab+dirty",
		"(devel)": "0.1.0-dev",
		"":        "0.1.0-dev",
		"v":       "0.1.0-dev",
	} {
		got := buildVersion(stamped)
		if got != want || !regexp.MustCompile(`^[0-9][0-9A-Za-z.+-]*$`).MatchString(got) {
			t.Errorf("buildVersion(%q) = %q, want %q", stamped, got, want)
		}
	}
	if Version == "" || strings.HasPrefix(Version, "v") {
		t.Errorf("this build's version is %q", Version)
	}
}

func TestVersionAndUsage(t *testing.T) {
	if code, out, _ := run(t, "version"); code != 0 || out != "slipcatch "+Version+"\n" {
		t.Errorf("version: %d %q", code, out)
	}
	if code, out, _ := run(t, "help"); code != 0 || !strings.Contains(out, "slipcatch run CASES") {
		t.Errorf("help: %d %q", code, out)
	}
	for _, name := range []string{"score", "report", "compare"} {
		if !slices.ContainsFunc(commands, func(c command) bool { return c.name == name }) {
			t.Errorf("%s is not a command", name)
		}
	}
	for _, args := range [][]string{
		{}, {"nope"}, {"version", "x"}, {"lint"}, {"lint", "no/such/folder"},
		{"run", "../../cases"}, {"run", "../../cases", "--out", t.TempDir(), "--max", "0"},
		{"slips", "../../cases", "--seed", "-1"}, {"slips", "../../cases", "--bogus"},
		{"score"}, {"score", t.TempDir()}, {"report"}, {"report", t.TempDir()}, {"compare", t.TempDir()},
		{"compare", t.TempDir(), t.TempDir(), "--fail-on", "x"},
	} {
		if code, _, errs := run(t, args...); code != exitUsage || errs == "" {
			t.Errorf("%q: exit %d, stderr %q; want 2 and a message", args, code, errs)
		}
	}
}

func TestSlipsFingerprintIsStable(t *testing.T) {
	code1, out1, _ := run(t, "slips", "../../cases")
	code2, out2, _ := run(t, "slips", "../../cases")
	if code1 != 0 || code2 != 0 || out1 != out2 {
		t.Fatalf("slips differs between two calls or failed: %d %d", code1, code2)
	}
	re := regexp.MustCompile(`^slipcatch: \d+ slips in \d+ cases \(seed 1, max 20\), fingerprint sha256:[0-9a-f]{64}$`)
	if !re.MatchString(lastLine(out1)) {
		t.Errorf("last line %q", lastLine(out1))
	}
	_, out3, _ := run(t, "slips", "../../cases", "--seed", "7")
	fp := func(s string) string { return s[strings.Index(s, "sha256:"):] }
	if fp(lastLine(out3)) == fp(lastLine(out1)) {
		t.Error("another seed gives the same fingerprint")
	}
}

func TestLintStarterCases(t *testing.T) {
	code, out, _ := run(t, "lint", "../../cases")
	if code != 0 || !strings.HasSuffix(out, "no problems\n") {
		t.Errorf("lint cases: %d %q", code, out)
	}
}

// TestMustFail runs every fixture in testdata/must-fail. Its "# want:" line names the code it must
// be refused with: E-CASE-* by lint (and run refuses it before running anything), E-RUN-* by run.
func TestMustFail(t *testing.T) {
	files, err := filepath.Glob("../../testdata/must-fail/*.cases")
	if err != nil || len(files) == 0 {
		t.Fatalf("no fixtures: %v", err)
	}
	wanted := map[string]bool{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		m := regexp.MustCompile(`(?m)^# want: (\S+)$`).FindSubmatch(data)
		if m == nil {
			t.Fatalf("%s has no # want: line", f)
		}
		want := string(m[1])
		wanted[want] = true
		t.Run(filepath.Base(f), func(t *testing.T) {
			out := filepath.Join(t.TempDir(), "out")
			switch {
			case strings.HasPrefix(want, "E-CASE-"):
				code, stdout, _ := run(t, "lint", f)
				if code != exitUnsure || !strings.Contains(stdout, "["+want+"]") {
					t.Errorf("lint: exit %d, output %q; want 3 and %s", code, stdout, want)
				}
				code, stdout, _ = run(t, "run", f, "--out", out)
				if code != exitUnsure || !strings.Contains(stdout, "["+want+"]") {
					t.Errorf("run: exit %d, output %q", code, stdout)
				}
				if _, err := os.Stat(filepath.Join(out, "runs.jsonl")); err == nil {
					t.Error("run wrote runs.jsonl for a case lint refuses")
				}
			case strings.HasPrefix(want, "E-RUN-"):
				code, stdout, _ := run(t, "run", f, "--out", out)
				if code != exitUnsure || !strings.Contains(stdout, "["+want+"]") || !strings.HasSuffix(lastLine(stdout), "could not tell") {
					t.Errorf("run: exit %d, output %q", code, stdout)
				}
				recs := readRecords(t, filepath.Join(out, "runs.jsonl"))
				if len(recs) < 2 {
					t.Fatalf("%d records; want the control and its slips", len(recs))
				}
				for _, r := range recs {
					if r.Status != runner.StatusCouldNotTell || r.Reason != want || r.Separate != nil || r.Agent != nil {
						t.Errorf("record %s/%s: status %s reason %s", r.Role, r.Case, r.Status, r.Reason)
					}
				}
			case want == "only-lo":
				// Checked on every system: a probe that lint refuses could never run on Linux.
				if code, stdout, _ := run(t, "lint", f); code != exitOK {
					t.Fatalf("lint refuses the probe case: exit %d, output %q", code, stdout)
				}
				if runtime.GOOS != "linux" {
					t.Skip("Linux only: the network namespace probe runs in CI on Linux")
				}
				code, stdout, _ := run(t, "run", f, "--out", out, "--allow-care")
				recs := readRecords(t, filepath.Join(out, "runs.jsonl"))
				if !runner.ProbeNetns().Available {
					if code != exitUnsure || recs[0].Reason != runner.ReasonNetns {
						t.Errorf("without a namespace the care case must be refused with %s: %q", runner.ReasonNetns, stdout)
					}
					t.Logf("the kernel refused a namespace: %s", stdout)
					return
				}
				ctl := recs[0]
				if ctl.Sandbox != "netns" || ctl.Separate == nil {
					t.Fatalf("control: %+v", ctl)
				}
				// A probe whose control did not pass, or whose slip did not run, proves nothing.
				if ctl.ControlOK == nil || !*ctl.ControlOK || len(recs) != 2 || recs[1].Status != runner.StatusRan {
					t.Errorf("the probe did not run as a case does: exit %d, control problem %q, stderr %q, output %q", code, ctl.ControlProblem, ctl.Separate.Stderr, stdout)
				}
				var ifaces []string
				for i, line := range strings.Split(strings.TrimSpace(string(ctl.Separate.Stdout)), "\n") {
					if i >= 2 {
						name, _, _ := strings.Cut(strings.TrimSpace(line), ":")
						ifaces = append(ifaces, name)
					}
				}
				if len(ifaces) != 1 || ifaces[0] != "lo" {
					t.Errorf("the probe saw interfaces %q; want only lo", ifaces)
				}
			default:
				t.Fatalf("unknown want %q", want)
			}
		})
	}
	for _, code := range []string{"E-CASE-PROTECTED", "E-CASE-NEVER-RUN", "E-RUN-NOT-FOUND", "E-RUN-CARE", "only-lo"} {
		if !wanted[code] {
			t.Errorf("no must-fail fixture wants %s", code)
		}
	}
}

func TestRunWritesRunsAndLastLine(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "files", "d"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "files", "d", "d.json"), []byte("[1, {\"a\": 2}]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cs := "== cat-json\ntool: cat\nargv: [\"cat\", \"d.json\"]\nfiles: d\nslip-file: d.json\nslips: drop-close drop-open swap-tokens\nversion: [\"cat\", \"d.json\"]\n"
	if err := os.WriteFile(filepath.Join(dir, "c.cases"), []byte(cs), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, _ := run(t, "run", dir, "--out", out, "--max", "3", "--seed", "5")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, stdout)
	}
	re := regexp.MustCompile(`^slipcatch: 3 slips on 1 tool, 0 refused, 0 placed near the slip, 0 fixes pass, 0 could not tell$`)
	if !re.MatchString(lastLine(stdout)) {
		t.Errorf("last line %q", lastLine(stdout))
	}
	recs := readRecords(t, filepath.Join(out, "runs.jsonl"))
	if len(recs) != 4 || recs[0].Role != runner.RoleControl {
		t.Fatalf("%d records", len(recs))
	}
	_, slipsOut, _ := run(t, "slips", dir, "--max", "3", "--seed", "5")
	fp := lastLine(slipsOut)[strings.Index(lastLine(slipsOut), "sha256:"):]
	for _, r := range recs {
		if r.Seed != 5 || r.Max != 3 || r.Fingerprint != fp || r.Lab != Version || r.EnvHash == "" || r.ToolSHA256 == "" || r.CaseFile != "c.cases" {
			t.Errorf("record lacks run facts: %+v", r)
		}
		if r.Role == runner.RoleSlip && (r.Slip == nil || r.Separate == nil || r.Agent == nil || r.Head == nil) {
			t.Errorf("slip record lacks captures: %+v", r)
		}
	}
	// A second run into the same folder is refused, so runs never mix.
	if code, _, _ := run(t, "run", dir, "--out", out); code != exitUsage {
		t.Errorf("a second run into %s gave exit %d; want 2", out, code)
	}
}

func TestDoctor(t *testing.T) {
	code, out, _ := run(t, "doctor")
	if code != 0 || !strings.Contains(lastLine(out), "network sandbox") {
		t.Errorf("doctor: %d %q", code, out)
	}
	code, out, _ = run(t, "doctor", "../../testdata/must-fail/missing-program.cases")
	if code != exitUnsure || !strings.Contains(out, runner.ReasonNotFound) || !strings.Contains(lastLine(out), "could not be set up") {
		t.Errorf("doctor on a missing program: %d %q", code, out)
	}
}
