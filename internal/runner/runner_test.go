package runner

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// tcase returns a case for argv, with a fixture folder holding files when files is not nil.
func tcase(t *testing.T, argv []string, files map[string]string) *cases.Case {
	t.Helper()
	dir := t.TempDir()
	c := &cases.Case{
		ID: "t", File: filepath.Join(dir, "t.cases"), Line: 1, Tool: argv[0], Argv: argv,
		ControlStderr: "empty", OS: "any", Version: []string{argv[0]},
	}
	if files != nil {
		c.Files = "fx"
		for name, body := range files {
			p := filepath.Join(dir, "files", "fx", name)
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	return c
}

func topts(t *testing.T) Options {
	return Options{Lab: "test", Seed: 1, Max: 20, TempDir: t.TempDir(), Netns: ProbeNetns()}
}

// runAll runs c with slips and returns its summary and records.
func runAll(t *testing.T, c *cases.Case, slips []slip.Slip, o Options) (Summary, []*Record) {
	t.Helper()
	var recs []*Record
	sum, err := RunCase(context.Background(), c, slips, o, func(r *Record) error {
		// Every record must survive a JSON round trip, as runs.jsonl stores it.
		b, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		var back Record
		if err := json.Unmarshal(b, &back); err != nil {
			t.Fatal(err)
		}
		recs = append(recs, &back)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(entries(t, o.TempDir)); n != 0 {
		t.Errorf("%d roots were left behind", n)
	}
	return sum, recs
}

func entries(t *testing.T, dir string) []os.DirEntry {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	return es
}

func TestEnvIsFixedAndNotInherited(t *testing.T) {
	t.Setenv("SLIPCATCH_LEAK", "1")
	t.Setenv("GOFLAGS", "-mod=mod")
	c := tcase(t, []string{"printenv"}, nil)
	_, recs := runAll(t, c, nil, topts(t))
	ctl := recs[0]
	if ctl.Status != StatusRan || ctl.ControlOK == nil || !*ctl.ControlOK {
		t.Fatalf("control did not pass: %+v", ctl)
	}
	// The /bin/sh that applies the limits sets PWD and SHLVL (and some shells _ or OLDPWD) itself.
	var got []string
	for _, v := range strings.Split(strings.TrimSpace(string(ctl.Separate.Stdout)), "\n") {
		name, _, _ := strings.Cut(v, "=")
		if !slices.Contains([]string{"PWD", "SHLVL", "OLDPWD", "_"}, name) {
			got = append(got, v)
		}
	}
	slices.Sort(got)
	want := slices.Clone(ctl.Env)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("the child saw\n%s\nthe record says\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for _, v := range got {
		if strings.HasPrefix(v, "SLIPCATCH_LEAK=") || strings.HasPrefix(v, "GOFLAGS=") {
			t.Errorf("%s was inherited", v)
		}
	}
	home, _ := os.UserHomeDir()
	for _, need := range []string{"HOME=$ROOT/home", "TMPDIR=$ROOT/tmp", "LC_ALL=C", "LANG=C", "TERM=dumb", "NO_COLOR=1",
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GOTOOLCHAIN=local", "GOPROXY=off",
		"CARGO_NET_OFFLINE=true", "npm_config_offline=true", "PIP_NO_INDEX=1",
		"DO_NOT_TRACK=1", "GH_TELEMETRY=false", "GH_NO_UPDATE_NOTIFIER=1", "NO_UPDATE_NOTIFIER=1",
		"npm_config_update_notifier=false", "NEXT_TELEMETRY_DISABLED=1", "DOTNET_CLI_TELEMETRY_OPTOUT=1",
		"HOMEBREW_NO_ANALYTICS=1", "GIT_CEILING_DIRECTORIES=$ROOT/..", "npm_config_fund=false", "npm_config_audit=false"} {
		if !slices.Contains(got, need) {
			t.Errorf("the child's environment lacks %s", need)
		}
	}
	if home != "" && slices.Contains(got, "HOME="+home) {
		t.Error("the child got the real HOME")
	}
	if ctl.EnvHash != EnvHash(ctl.Env) || !strings.HasPrefix(ctl.EnvHash, "sha256:") {
		t.Errorf("env hash %q does not match the recorded environment", ctl.EnvHash)
	}
	envPath, _ := exec.LookPath("printenv")
	if !strings.HasPrefix(got[slices.IndexFunc(got, func(s string) bool { return strings.HasPrefix(s, "PATH=") })], "PATH="+filepath.Dir(envPath)+":") {
		t.Errorf("PATH does not start with the program's folder %s", filepath.Dir(envPath))
	}
}

func TestFreshRootAndToolRecord(t *testing.T) {
	c := tcase(t, []string{"pwd"}, map[string]string{"a.txt": "a"})
	o := topts(t)
	_, recs := runAll(t, c, nil, o)
	ctl := recs[0]
	if string(ctl.Separate.Stdout) != "$ROOT/work\n" {
		t.Errorf("the program ran in %q, not in $ROOT/work", ctl.Separate.Stdout)
	}
	if string(ctl.Head) != "$ROOT/work\n" {
		t.Errorf("head %q", ctl.Head)
	}
	p, err := Resolve("pwd", exec.LookPath)
	if err != nil {
		t.Fatal(err)
	}
	if ctl.ToolPath != p.Path || ctl.ToolSHA256 != p.SHA256 || !filepath.IsAbs(ctl.ToolPath) {
		t.Errorf("tool %q %q, want %q %q", ctl.ToolPath, ctl.ToolSHA256, p.Path, p.SHA256)
	}
	if ctl.VersionExit == nil || ctl.VersionOutput == nil {
		t.Error("the version command's output and exit are not recorded")
	}
}

func TestLimitsAreApplied(t *testing.T) {
	c := tcase(t, []string{"sh", "-c", "ulimit -t; ulimit -f"}, nil)
	_, recs := runAll(t, c, nil, topts(t))
	if got := string(recs[0].Separate.Stdout); got != "20\n20480\n" {
		t.Errorf("the run's limits are %q, want CPU 20 and file size 20480", got)
	}
}

// TestLimitScriptInEveryShell runs UlimitScript in dash too, which is /bin/sh on Debian and
// Ubuntu. dash takes one limit per ulimit call: "ulimit -t 20 -f 20480" set neither limit there
// and wrote "too many arguments" to the stderr of every run.
func TestLimitScriptInEveryShell(t *testing.T) {
	ran := 0
	for _, shell := range []string{Shell, "/bin/dash", "/bin/bash"} {
		if _, err := os.Stat(shell); err != nil {
			continue
		}
		ran++
		// The same shell prints the limits, so that both sides count file sizes in the same unit.
		var stdout, stderr strings.Builder
		cmd := exec.Command(shell, "-c", UlimitScript, "sh", shell, "-c", "ulimit -t; ulimit -f")
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil || stdout.String() != "20\n20480\n" || stderr.Len() != 0 {
			t.Errorf("%s: limits %q, stderr %q, %v; want CPU 20, file size 20480 and no stderr", shell, stdout.String(), stderr.String(), err)
		}
	}
	if ran == 0 {
		t.Fatalf("%s is missing", Shell)
	}
	// A limit that cannot be set stops the script before the program runs.
	out, err := exec.Command(Shell, "-c", strings.Replace(UlimitScript, "-t 20", "-t nonsense", 1), "sh", "echo", "ran").CombinedOutput()
	if err == nil || strings.Contains(string(out), "ran") {
		t.Errorf("the program ran without its limit: %q, %v", out, err)
	}
}

// TestLimitsThatCannotBeSet: a caller that has a lower hard limit cannot be given the wrapper's
// limits, and only root may raise one. The wrapper then ends before the tool starts, with exit
// status 1 (dash: 2) and a message of its own, which a case that expects that status and any
// stderr took for its control. Now nothing runs and every record could not tell. A limit, once
// lowered, stays for the life of a process, so the test runs itself again under a CPU limit of 10
// seconds.
func TestLimitsThatCannotBeSet(t *testing.T) {
	const child = "SLIPCATCH_TEST_LOW_LIMIT"
	if os.Getenv(child) == "" {
		if os.Geteuid() == 0 {
			t.Skip("root may raise a hard limit")
		}
		cmd := exec.Command(Shell, "-c", `ulimit -t 10 && exec "$@"`, "sh", os.Args[0], "-test.run=^TestLimitsThatCannotBeSet$", "-test.v")
		cmd.Env = append(os.Environ(), child+"=1")
		out, err := cmd.CombinedOutput()
		if err != nil || !strings.Contains(string(out), "nothing ran, as it must") {
			t.Errorf("under a hard limit of 10 seconds: %v\n%s", err, out)
		}
		return
	}
	if limitsProblem() == "" {
		t.Fatal("the limits can be set here although this process may use 10 seconds only")
	}
	for _, expect := range []int{1, 2} {
		c := tcase(t, []string{"sh", "-c", "echo no >&2; exit " + strconv.Itoa(expect)}, nil)
		c.Expect, c.ControlStderr = expect, "any"
		sum, recs := runAll(t, c, nil, topts(t))
		if sum.Reason != ReasonSetup || !strings.Contains(sum.Detail, "the limits of a run cannot be set here") ||
			recs[0].Status != StatusCouldNotTell || recs[0].Separate != nil || recs[0].ControlOK != nil {
			t.Errorf("a case that expects exit %d: reason %q, detail %q, control %+v", expect, sum.Reason, sum.Detail, recs[0])
		}
	}
	t.Log("nothing ran, as it must")
}

func TestTimeoutKillsTheProcessGroup(t *testing.T) {
	r, err := newRoot(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.remove()
	start := time.Now()
	// The background sleep keeps stdout open; only a group kill and WaitDelay end the run.
	res, err := execOnce(context.Background(), r, Env(r.dir, []string{"/bin"}),
		[]string{"sh", "-c", "sleep 30 & echo $!; wait"}, false, 300*time.Millisecond, CaptureCap, false)
	if err != nil {
		t.Fatal(err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("the run took %v; the time-out did not stop it", d)
	}
	if !res.timedOut || res.signal == "" {
		t.Errorf("timed out %v, signal %q", res.timedOut, res.signal)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(res.out.bytes())))
	if err != nil {
		t.Fatalf("no pid in %q", res.out.bytes())
	}
	// A killed child stays in the process table until its new parent reaps it: ask for 2 seconds.
	gone := false
	for i := 0; i < 40 && !gone; i++ {
		time.Sleep(50 * time.Millisecond)
		gone = syscall.Kill(pid, 0) != nil
	}
	if !gone {
		_ = syscall.Kill(pid, syscall.SIGKILL)
		t.Error("the background child outlived the time-out")
	}
	if WallLimit != 20*time.Second || WaitDelay != time.Second {
		t.Error("the wall limit must be 20 s and WaitDelay 1 s")
	}
}

func TestCaptureCap(t *testing.T) {
	c := tcase(t, []string{"head", "-c", "5000", "/dev/zero"}, nil)
	o := topts(t)
	o.Cap = 1000
	r, err := newRoot(o.TempDir, "")
	if err != nil {
		t.Fatal(err)
	}
	defer r.remove()
	x := &executor{ctx: context.Background(), o: o, c: c, dirs: []string{"/usr/bin"}}
	x.o.defaults()
	var rec Record
	if err := x.pair(&rec, c.Argv, nil); err != nil {
		t.Fatal(err)
	}
	if len(rec.Separate.Stdout) != 1000 || !rec.Separate.StdoutCut || rec.Separate.StdoutBytes != 5000 {
		t.Errorf("stdout kept %d bytes of %d, cut %v", len(rec.Separate.Stdout), rec.Separate.StdoutBytes, rec.Separate.StdoutCut)
	}
	if len(rec.Agent.View) != 1000 || !rec.Agent.Cut || rec.Agent.Bytes != 5000 {
		t.Errorf("agent view kept %d bytes of %d, cut %v", len(rec.Agent.View), rec.Agent.Bytes, rec.Agent.Cut)
	}
	if CaptureCap != 1<<20 {
		t.Error("the capture cap must be 1 MiB")
	}
}

func TestNotFoundIsCouldNotTell(t *testing.T) {
	c := tcase(t, []string{"slipcatch-no-such-program", "--flag"}, nil)
	slips := slip.Enumerate(c, nil)
	sum, recs := runAll(t, c, slips, topts(t))
	if sum.Reason != ReasonNotFound || sum.CouldNotTell != len(slips) || len(recs) != len(slips)+1 {
		t.Fatalf("summary %+v, %d records", sum, len(recs))
	}
	for _, r := range recs {
		if r.Status != StatusCouldNotTell || r.Reason != ReasonNotFound || r.Separate != nil {
			t.Errorf("record %+v", r)
		}
	}
	// A program needed beside argv[0] counts as well.
	c2 := tcase(t, []string{"cat"}, nil)
	c2.Needs = []string{"slipcatch-no-such-program"}
	if sum, _ := runAll(t, c2, nil, topts(t)); sum.Reason != ReasonNotFound {
		t.Errorf("a missing needs program gave %+v", sum)
	}
}

func TestControlRunsFirstAndGatesSlips(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		set  func(c *cases.Case)
		ok   bool
	}{
		{"wrong exit", []string{"sh", "-c", "exit 1", "--flag"}, nil, false},
		{"stderr not empty", []string{"sh", "-c", "echo noise >&2", "--flag"}, nil, false},
		{"stderr allowed", []string{"sh", "-c", "echo noise >&2", "--flag"}, func(c *cases.Case) { c.ControlStderr = "any" }, true},
		{"expected exit", []string{"sh", "-c", "exit 3", "--flag"}, func(c *cases.Case) { c.Expect = 3 }, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := tcase(t, tt.argv, nil)
			if tt.set != nil {
				tt.set(c)
			}
			slips := slip.Enumerate(c, nil)
			if len(slips) == 0 {
				t.Fatal("no slips")
			}
			sum, recs := runAll(t, c, slips, topts(t))
			if recs[0].Role != RoleControl || recs[0].ControlOK == nil {
				t.Fatalf("the first record is not the control: %+v", recs[0])
			}
			if *recs[0].ControlOK != tt.ok {
				t.Fatalf("control ok = %v (%s), want %v", *recs[0].ControlOK, recs[0].ControlProblem, tt.ok)
			}
			for _, r := range recs[1:] {
				if tt.ok && r.Status != StatusRan {
					t.Errorf("slip %s did not run: %+v", r.Slip.ID, r)
				}
				if !tt.ok && (r.Status != StatusCouldNotTell || r.Reason != ReasonControl || r.Separate != nil) {
					t.Errorf("slip %s ran or was scored after a failed control: %+v", r.Slip.ID, r)
				}
			}
			if !tt.ok && sum.CouldNotTell != len(slips) {
				t.Errorf("summary %+v", sum)
			}
		})
	}
}

func TestCareNeedsAllowCare(t *testing.T) {
	c := tcase(t, []string{"echo", "--hello"}, nil)
	c.Care = true
	slips := slip.Enumerate(c, nil)
	sum, recs := runAll(t, c, slips, topts(t))
	if sum.Reason != ReasonCare || recs[0].Separate != nil {
		t.Fatalf("a care case ran without --allow-care: %+v", sum)
	}
	o := topts(t)
	o.AllowCare = true
	sum, _ = runAll(t, c, slips, o)
	if runtime.GOOS == "linux" && !o.Netns.Available {
		if sum.Reason != ReasonNetns {
			t.Errorf("a care case ran on Linux without a network namespace: %+v", sum)
		}
		return
	}
	if sum.Reason != "" {
		t.Errorf("with --allow-care the case could not tell: %+v", sum)
	}
}

func TestSlipGuardsAtRunTime(t *testing.T) {
	// The control passes (sh exits 0 and prints nothing); each slip breaks a guard and must not run.
	c := tcase(t, []string{"sh", "-c", "exit 0", "--dry-run", "mr"}, nil)
	moves := slip.Slip{Case: "t", ID: "swap@3", Kind: cases.Swap, Family: slip.FamilyArg,
		Argv: []string{"sh", "-c", "exit 0", "mr", "--dry-run"}, Place: slip.Place{Arg: 3}}
	letter := 0
	neverRun := slip.Slip{Case: "t", ID: "subcommand-typo@4:0", Kind: cases.SubcommandTypo, Family: slip.FamilyArg,
		Argv: []string{"sh", "-c", "exit 0", "--dry-run", "rm"}, Place: slip.Place{Arg: 4, Letter: &letter}}
	if slip.Verify(c, neverRun) != nil {
		t.Fatal("the never-run slip must pass Verify, so that only the never-run guard stops it")
	}
	_, recs := runAll(t, c, []slip.Slip{moves, neverRun}, topts(t))
	if recs[0].ControlOK == nil || !*recs[0].ControlOK {
		t.Fatalf("control: %+v", recs[0])
	}
	if recs[1].Reason != ReasonProtect || recs[1].Separate != nil {
		t.Errorf("a slip that moves a protected token ran: %+v", recs[1])
	}
	if recs[2].Reason != ReasonNeverRun || recs[2].Separate != nil {
		t.Errorf("a slip with a never-run token ran: %+v", recs[2])
	}
}

func TestFileSlipIsAppliedInTheCopyOnly(t *testing.T) {
	c := tcase(t, []string{"cat", "d.json"}, map[string]string{"d.json": "[1, 2]\n"})
	c.SlipFile = "d.json"
	c.Slips = cases.FileKinds
	src := c.SlipFileSource()
	data, err := os.ReadFile(src)
	if err != nil {
		t.Fatal(err)
	}
	slips := slip.Enumerate(c, data)
	_, recs := runAll(t, c, slips, topts(t))
	for _, r := range recs[1:] {
		want := string(r.Slip.Apply(data))
		if string(r.Separate.Stdout) != want || string(r.Agent.View) != want {
			t.Errorf("%s: the tool read %q, want %q", r.Slip.ID, r.Separate.Stdout, want)
		}
		if r.FileSHA256 != BytesSHA256(data) {
			t.Errorf("%s: file hash %s", r.Slip.ID, r.FileSHA256)
		}
	}
	after, _ := os.ReadFile(src)
	if string(after) != string(data) {
		t.Error("the fixture itself was changed")
	}
}

func TestHeadStripsANSIAndRoot(t *testing.T) {
	c := tcase(t, []string{"sh", "-c", `printf '\033[31mred\033[0m %s\n' "$PWD"; printf '%0300d' 0`}, nil)
	_, recs := runAll(t, c, nil, topts(t))
	h := string(recs[0].Head)
	if !strings.HasPrefix(h, "red $ROOT/work\n") || len(h) != HeadBytes {
		t.Errorf("head %q (%d bytes)", h, len(h))
	}
	if !strings.Contains(string(recs[0].Agent.View), "\x1b[31m") {
		t.Error("the stored agent view must keep its escapes; only the head drops them")
	}
	if HeadBytes != 200 {
		t.Error("HeadBytes must be 200")
	}
}

func TestNondeterministicFlag(t *testing.T) {
	counter := filepath.Join(t.TempDir(), "n")
	c := tcase(t, []string{"sh", "-c", "echo x >> " + counter + "; cat " + counter}, nil)
	o := topts(t)
	x := &executor{ctx: context.Background(), o: o, c: c, dirs: []string{"/bin"}}
	x.o.defaults()
	var rec Record
	if err := x.pair(&rec, c.Argv, nil); err != nil {
		t.Fatal(err)
	}
	if !rec.Nondeterministic {
		t.Error("output that grows between the two runs is not marked nondeterministic")
	}
	c2 := tcase(t, []string{"sh", "-c", "echo out; echo err >&2"}, nil)
	x.c = c2
	var rec2 Record
	if err := x.pair(&rec2, c2.Argv, nil); err != nil {
		t.Fatal(err)
	}
	if rec2.Nondeterministic || string(rec2.Separate.Stdout) != "out\n" || string(rec2.Separate.Stderr) != "err\n" || len(rec2.Agent.View) != 8 {
		t.Errorf("separate %q %q, agent %q, nondeterministic %v", rec2.Separate.Stdout, rec2.Separate.Stderr, rec2.Agent.View, rec2.Nondeterministic)
	}
}

func TestProgramRunsByItsResolvedPath(t *testing.T) {
	// A fake "cat" in a folder of its own, while the system has a real cat in /bin: the child's
	// PATH must find exactly the file that was resolved, not the system's.
	dir := t.TempDir()
	tool := filepath.Join(dir, "cat")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\necho \"$0\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	c := tcase(t, []string{"cat"}, nil)
	o := topts(t)
	o.LookPath = func(name string) (string, error) {
		if name == "cat" {
			return tool, nil
		}
		return exec.LookPath(name)
	}
	_, recs := runAll(t, c, nil, o)
	if recs[0].Separate == nil {
		t.Fatalf("the control did not run: %s", recs[0].Detail)
	}
	if recs[0].ToolPath != tool {
		t.Errorf("tool path %q, want %q", recs[0].ToolPath, tool)
	}
	if got := strings.TrimSpace(string(recs[0].Separate.Stdout)); got != tool {
		t.Errorf("the shell ran %q, want %q", got, tool)
	}
}

func TestTextRoundTrip(t *testing.T) {
	for _, in := range []Text{Text("plain"), Text("caf\xc3\xa9"), Text("\xff\xfe bad"), Text("")} {
		b, err := json.Marshal(in)
		if err != nil {
			t.Fatal(err)
		}
		var out Text
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err)
		}
		if string(out) != string(in) {
			t.Errorf("%q came back as %q via %s", in, out, b)
		}
	}
}

func TestProbeNetns(t *testing.T) {
	n := ProbeNetns()
	if runtime.GOOS != "linux" {
		if n.Available || !strings.Contains(n.Why, "no network sandbox") {
			t.Errorf("on %s: %+v", runtime.GOOS, n)
		}
		return
	}
	t.Logf("netns: %+v", n)
}

func TestCaseEnvIsAddedAndRecorded(t *testing.T) {
	c := tcase(t, []string{"printenv"}, nil)
	c.Env = []string{"DOCKER_HOST=unix://$ROOT/no-such.sock", "GH_HOST=no-such-host.invalid"}
	_, recs := runAll(t, c, nil, topts(t))
	ctl := recs[0]
	out := strings.Split(strings.TrimSpace(string(ctl.Separate.Stdout)), "\n")
	// The child saw the run's real root, which the stored capture shows as $ROOT.
	for _, want := range []string{"DOCKER_HOST=unix://$ROOT/no-such.sock", "GH_HOST=no-such-host.invalid"} {
		if !slices.Contains(out, want) {
			t.Errorf("the child's environment lacks %s: %q", want, out)
		}
		if !slices.Contains(ctl.Env, want) {
			t.Errorf("the recorded environment lacks %s", want)
		}
	}
	plain := Env("$ROOT", []string{filepath.Dir(ctl.ToolPath)})
	if ctl.EnvHash != EnvHash(ctl.Env) || ctl.EnvHash == EnvHash(plain) {
		t.Error("the env lines are not part of the environment hash")
	}
	// Env itself refuses to loosen a built-in, even for a case that skipped lint.
	env := Env("/r", nil, "HOME=/elsewhere", "lc_all=de_DE", "DOCKER_CONFIG=$ROOT/y", "X=$ROOT/y")
	if slices.Contains(env, "HOME=/elsewhere") || slices.Contains(env, "lc_all=de_DE") || !slices.Contains(env, "DOCKER_CONFIG=/r/y") || slices.Contains(env, "X=/r/y") {
		t.Errorf("Env = %q", env)
	}
}

// TestEnvDropsLinesThatReachOut checks the runner's own guard: lines that turn telemetry back on or
// point at a network host are dropped even for a case that skipped lint.
func TestEnvDropsLinesThatReachOut(t *testing.T) {
	keep := []string{"DOCKER_HOST=unix://$ROOT/no-such.sock", "GH_HOST=no-such-host.invalid"}
	drop := []string{"GH_TELEMETRY=true", "do_not_track=0", "HOMEBREW_NO_ANALYTICS=0",
		"DOCKER_HOST=tcp://10.0.0.1:2375", "GH_ENTERPRISE_URL=https://api.github.com", "GH_HOST=github.com",
		"X=$HOME", "X=/Users/someone"}
	env := Env("/r", nil, append(slices.Clone(keep), drop...)...)
	for _, k := range []string{"DOCKER_HOST=unix:///r/no-such.sock", "GH_HOST=no-such-host.invalid"} {
		if !slices.Contains(env, k) {
			t.Errorf("Env dropped %s: %q", k, env)
		}
	}
	for _, d := range drop {
		if slices.Contains(env, d) || slices.Contains(env, strings.ReplaceAll(d, "$ROOT", "/r")) {
			t.Errorf("Env kept %s", d)
		}
	}
	for _, v := range []string{"GH_TELEMETRY=false", "DO_NOT_TRACK=1", "HOMEBREW_NO_ANALYTICS=1"} {
		if !slices.Contains(env, v) {
			t.Errorf("Env lacks %s", v)
		}
	}
	if EnvHash(Env("$ROOT", nil)) == EnvHash(Env("$ROOT", nil)[:14]) {
		t.Error("the telemetry opt-outs are not part of the environment hash")
	}
}

func TestRunDateFromAFixedClock(t *testing.T) {
	// 23:59:59 at UTC-5 is already the next day in UTC.
	fixed := time.Date(2026, 12, 19, 23, 59, 59, 0, time.FixedZone("EST", -5*3600))
	if got := RunDate(fixed); got != "2026-12-20" {
		t.Fatalf("RunDate = %q, want 2026-12-20", got)
	}
	calls := 0
	o := topts(t)
	o.Now = func() time.Time { calls++; return fixed.Add(time.Duration(calls) * 24 * time.Hour) }
	c := tcase(t, []string{"cat", "d.json"}, map[string]string{"d.json": "[1]\n"})
	c.SlipFile, c.Slips = "d.json", []string{cases.DropClose, cases.DropOpen}
	slips := slip.Enumerate(c, []byte("[1]\n"))
	_, recs := runAll(t, c, slips, o)
	if len(recs) != 3 {
		t.Fatalf("%d records", len(recs))
	}
	for _, r := range recs {
		if r.Date != "2026-12-21" {
			t.Errorf("%s record date %q; want the clock's first reading, 2026-12-21, in every record", r.Role, r.Date)
		}
	}
	if calls != 1 {
		t.Errorf("the clock was read %d times; once per run is enough", calls)
	}
	// A date set by the caller wins, so the cases of one run share it.
	o.Date = "2026-01-02"
	_, recs = runAll(t, c, slips, o)
	for _, r := range recs {
		if r.Date != "2026-01-02" {
			t.Errorf("record date %q, want the caller's 2026-01-02", r.Date)
		}
	}
	b, _ := json.Marshal(recs[0])
	if !strings.Contains(string(b), `"date":"2026-01-02"`) {
		t.Errorf("the runs.jsonl line lacks the date: %s", b)
	}
	// Records written without running anything carry the date too.
	c.Care = true
	_, recs = runAll(t, c, slips, o)
	if recs[0].Reason != ReasonCare || recs[0].Date != "2026-01-02" {
		t.Errorf("refused record: reason %s date %q", recs[0].Reason, recs[0].Date)
	}
}
