package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/score"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// storedRun copies the stored real jq run into a new results folder.
func storedRun(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile("../../testdata/runs/jq/runs.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "runs.jsonl"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// stubRerun replaces the engine's rerun for one test. The stub gives back the stored control and
// makes every fix exit 9, so nothing runs.
func stubRerun(t *testing.T, fn func()) {
	t.Helper()
	old := rerunCase
	t.Cleanup(func() { rerunCase = old })
	recs := readRecords(t, "../../testdata/runs/jq/runs.jsonl")
	rerunCase = func(ctx context.Context, c *cases.Case, sha string, slips []slip.Slip, fixesFor func(int, []byte) []runner.Fix, o runner.Options) (runner.FixRun, []runner.SlipRerun, error) {
		fn()
		var ctl runner.FixRun
		views := map[string][]byte{}
		for _, r := range recs {
			if r.Case != c.ID {
				continue
			}
			if r.Role == runner.RoleControl {
				ctl = runner.FixRun{Status: runner.StatusRan, Exit: r.Separate.Exit, Stdout: r.Separate.Stdout}
			} else if r.Slip != nil && r.Agent != nil {
				views[r.Slip.ID] = r.Agent.View
			}
		}
		out := make([]runner.SlipRerun, len(slips))
		for i, s := range slips {
			fixes := fixesFor(i, views[s.ID])
			out[i] = runner.SlipRerun{Status: runner.StatusRan, View: views[s.ID], Fixes: make([]runner.FixRun, len(fixes))}
			for k := range fixes {
				out[i].Fixes[k] = runner.FixRun{Status: runner.StatusRan, Exit: 9}
			}
		}
		return ctl, out, nil
	}
}

// TestScoreNoRerunRunsNothing is R1 C1: score runs nothing unless given --rerun with case files,
// with or without the old --no-rerun flag; with --rerun cases/jq.cases it reruns the jq fixes.
func TestScoreNoRerunRunsNothing(t *testing.T) {
	dir := storedRun(t)
	stubRerun(t, func() { t.Fatal("score without --rerun called the runner") })
	const last = "slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell; 3 fixes not judged: not rerun (score DIR --rerun CASES reruns them)"
	for _, args := range [][]string{{"score", dir}, {"score", dir, "--no-rerun"}} {
		code, out, _ := run(t, args...)
		if code != 0 || lastLine(out) != last {
			t.Errorf("%v: %d, last line %q", args, code, lastLine(out))
		}
	}

	calls := 0
	stubRerun(t, func() { calls++ })
	code, out, _ := run(t, "score", dir, "--rerun", "../../cases/jq.cases")
	if code != 0 || calls == 0 {
		t.Fatalf("score --rerun: %d calls, %d %s", calls, code, out)
	}
	if want := "slipcatch: 73 slips on 1 tool, 67 refused, 57 placed near the slip, 0 fixes pass, 0 could not tell"; lastLine(out) != want {
		t.Errorf("last line %q", lastLine(out))
	}
	// Case files without --rerun, and --rerun without case files, are usage errors.
	for _, args := range [][]string{{"score", dir, "../../cases/jq.cases"}, {"score", dir, "--rerun"}} {
		if code, _, _ := run(t, args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

// TestScoreRerunsOnlyNamedCases is R1 C1's reproduction through the command: a results folder
// whose stored case was changed is not rerun, even with --rerun naming the real case file.
func TestScoreRerunsOnlyNamedCases(t *testing.T) {
	b, err := os.ReadFile("../../testdata/runs/jq/runs.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	for _, line := range bytes.Split(bytes.TrimSpace(b), []byte("\n")) {
		var m map[string]any
		if err := json.Unmarshal(line, &m); err != nil {
			t.Fatal(err)
		}
		if m["role"] == "control" {
			m["case_text"] = m["case_text"].(string) + "may-try: --evil\n"
		}
		line, _ = json.Marshal(m)
		out.Write(line)
		out.WriteByte('\n')
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "runs.jsonl"), out.Bytes(), 0o644)
	stubRerun(t, func() { t.Fatal("a changed stored case was rerun") })
	code, stdout, _ := run(t, "score", dir, "--rerun", "../../cases/jq.cases")
	if code != 0 || !strings.Contains(lastLine(stdout), "3 fixes not judged: not rerun") {
		t.Errorf("score: %d %q", code, lastLine(stdout))
	}
	f, err := os.Open(filepath.Join(dir, "scores.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	lines, err := score.ReadLines(f)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lines {
		if l.S5.Outcome == score.Unsure && !strings.Contains(l.S5.Why, "differs from the case that ran") {
			t.Errorf("%s %s: S5 why %q", l.Case, l.Slip.ID, l.S5.Why)
		}
	}
}

// TestScoreTwiceIsByteIdentical scores a stored run folder twice, with and without reruns.
func TestScoreTwiceIsByteIdentical(t *testing.T) {
	stubRerun(t, func() {})
	for _, args := range [][]string{nil, {"--rerun", "../../cases/jq.cases"}} {
		dir := storedRun(t)
		var got [2][]byte
		for i := range got {
			if code, out, _ := run(t, append([]string{"score", dir}, args...)...); code != 0 {
				t.Fatalf("score %v: %d %s", args, code, out)
			}
			b, err := os.ReadFile(filepath.Join(dir, "scores.jsonl"))
			if err != nil {
				t.Fatal(err)
			}
			got[i] = b
		}
		if !bytes.Equal(got[0], got[1]) || len(got[0]) == 0 {
			t.Errorf("score %v twice gave different scores.jsonl", args)
		}
	}
}

func TestReportOnStoredRun(t *testing.T) {
	dir := storedRun(t)
	if code, out, _ := run(t, "score", dir, "--no-rerun"); code != 0 {
		t.Fatalf("score: %s", out)
	}
	out := t.TempDir()
	code, stdout, _ := run(t, "report", dir, "--out", out)
	if code != 0 {
		t.Fatalf("report: %d %s", code, stdout)
	}
	want := "slipcatch: report on 73 slips on 1 tool written to " + out + ": scorecard.json, scorecard.md, worst.md, rows.draft with 64 draft rows"
	if lastLine(stdout) != want {
		t.Errorf("last line %q", lastLine(stdout))
	}
	var sc map[string]any
	b, err := os.ReadFile(filepath.Join(out, "scorecard.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &sc); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"format", "lab", "os", "arch", "date", "seed", "max", "fingerprint", "rules", "j1_rule", "j1_note", "slips", "tools"} {
		if _, ok := sc[key]; !ok {
			t.Errorf("scorecard.json lacks %q", key)
		}
	}
	md, _ := os.ReadFile(filepath.Join(out, "scorecard.md"))
	if !strings.Contains(string(md), "67/73, 91.8% (83.2–96.2)") || !strings.Contains(string(md), score.J1Note) {
		t.Errorf("scorecard.md:\n%s", md)
	}
	// Scores that do not belong to the runs are refused.
	other := storedRun(t)
	os.WriteFile(filepath.Join(other, "scores.jsonl"), []byte("{}\n"), 0o644)
	if code, stdout, _ := run(t, "report", other, "--out", t.TempDir()); code == 0 {
		t.Errorf("report used scores that do not match the runs: %s", stdout)
	}
}

func TestReportRefusesPrivatePaths(t *testing.T) {
	src := "../../testdata/must-fail/results-private"
	dir := t.TempDir()
	for _, name := range []string{"runs.jsonl", "scores.jsonl"} {
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			t.Fatal(err)
		}
		os.WriteFile(filepath.Join(dir, name), b, 0o644)
	}
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, _ := run(t, "report", dir, "--out", out)
	if code != exitUnsure || !strings.HasSuffix(lastLine(stdout), "[E-RESULT-PRIVATE]") || !strings.Contains(stdout, "runs.jsonl:1:") {
		t.Errorf("report on a private folder: %d %s", code, stdout)
	}
	if _, err := os.Stat(out); err == nil {
		t.Error("report wrote output for a private folder")
	}
}

// flip makes n refused slips of a scored folder accepted, as a worse build of the tool would.
func flip(t *testing.T, dir string, n int) {
	t.Helper()
	f, err := os.Open(filepath.Join(dir, "scores.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	sc := bufio.NewScanner(f)
	sc.Buffer(nil, 64<<20)
	for sc.Scan() {
		var l score.Line
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			t.Fatal(err)
		}
		if l.S1.Outcome == score.Pass && n > 0 {
			n--
			l.S1.Outcome = score.Fail
		}
		b, _ := marshalLine(l)
		out.Write(b)
	}
	f.Close()
	os.WriteFile(filepath.Join(dir, "scores.jsonl"), out.Bytes(), 0o644)
}

func TestCompare(t *testing.T) {
	a, b := storedRun(t), storedRun(t)
	for _, d := range []string{a, b} {
		if code, out, _ := run(t, "score", d, "--no-rerun"); code != 0 {
			t.Fatalf("score: %s", out)
		}
	}
	code, out, _ := run(t, "compare", a, b)
	if code != 0 || lastLine(out) != "slipcatch: compared 4 shares on 1 tool; no --fail-on threshold set" {
		t.Errorf("compare: %d %q", code, lastLine(out))
	}
	if !strings.Contains(out, "refused: n = slips that ran and could tell") {
		t.Errorf("compare does not state the bases:\n%s", out)
	}
	code, out, _ = run(t, "compare", a, b, "--fail-on", "0")
	if code != 0 || !strings.Contains(lastLine(out), "none dropped by more than 0 points") {
		t.Errorf("compare equal: %d %q", code, lastLine(out))
	}
	flip(t, b, 30)
	code, out, _ = run(t, "compare", a, b, "--fail-on", "5")
	if code != exitFail || !strings.HasPrefix(lastLine(out), "slipcatch: FAILED: 1 of 4 shares dropped by more than 5 points") {
		t.Errorf("compare with a drop: %d %q\n%s", code, lastLine(out), out)
	}
	// R1 M3: a gate that compares nothing (the tool is only in one folder) cannot pass.
	c := storedRun(t)
	for _, name := range []string{"runs.jsonl"} {
		p := filepath.Join(c, name)
		data, _ := os.ReadFile(p)
		os.WriteFile(p, bytes.ReplaceAll(data, []byte(`"tool":"jq"`), []byte(`"tool":"jx"`)), 0o644)
	}
	if code, out, _ := run(t, "score", c); code != 0 {
		t.Fatalf("score: %s", out)
	}
	code, out, _ = run(t, "compare", a, c, "--fail-on", "5")
	if code != exitUnsure || !strings.Contains(lastLine(out), "compared 0 shares") {
		t.Errorf("compare with nothing in common: %d %q", code, lastLine(out))
	}
	// The other direction is a rise, not a drop.
	if code, out, _ := run(t, "compare", b, a, "--fail-on", "5"); code != 0 {
		t.Errorf("a rise failed: %q", lastLine(out))
	}
	if code, _, _ := run(t, "compare", a, t.TempDir()); code != exitUsage {
		t.Errorf("a folder without scores.jsonl gave %d", code)
	}
}

// TestRunWritesScores: run also scores, and its last line carries the real counts.
func TestRunWritesScores(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "files", "d"), 0o755)
	os.WriteFile(filepath.Join(dir, "files", "d", "d.json"), []byte("[1, {\"a\": 2}]\n"), 0o644)
	cs := "== cat-json\ntool: cat\nargv: [\"cat\", \"d.json\"]\nfiles: d\nslip-file: d.json\nslips: drop-close\nversion: [\"cat\", \"d.json\"]\n"
	os.WriteFile(filepath.Join(dir, "c.cases"), []byte(cs), 0o644)
	out := filepath.Join(t.TempDir(), "out")
	code, stdout, _ := run(t, "run", dir, "--out", out, "--max", "2")
	if code != 0 {
		t.Fatalf("run: %d %s", code, stdout)
	}
	b, err := os.ReadFile(filepath.Join(out, "scores.jsonl"))
	if err != nil || bytes.Count(b, []byte("\n")) != 2 {
		t.Fatalf("scores.jsonl: %v %q", err, b)
	}
	recs := readRecords(t, filepath.Join(out, "runs.jsonl"))
	if recs[0].Date == "" || recs[0].CaseText == "" || len(recs[0].Fixture) != 1 {
		t.Errorf("the control record lacks date, case_text or fixture: %+v", recs[0])
	}
}

// TestRunScrubsTMPDIRInBase64 runs a case whose output is not UTF-8 and holds the caller's
// TMPDIR, so runs.jsonl stores it as base64; the stored bytes must hold $TMPDIR instead.
func TestRunScrubsTMPDIRInBase64(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "files", "d"), 0o755)
	body := append([]byte("[1, \""+tmp+"/z\"]\n"), 0xff, '\n')
	os.WriteFile(filepath.Join(dir, "files", "d", "d.txt"), body, 0o644)
	cs := "== cat-bin\ntool: cat\nargv: [\"cat\", \"d.txt\"]\nfiles: d\nslip-file: d.txt\nslips: drop-close\nversion: [\"cat\", \"d.txt\"]\n"
	os.WriteFile(filepath.Join(dir, "c.cases"), []byte(cs), 0o644)
	out := filepath.Join(t.TempDir(), "out")
	if code, stdout, _ := run(t, "run", dir, "--out", out, "--max", "1"); code != 0 {
		t.Fatalf("run: %d %s", code, stdout)
	}
	b, err := os.ReadFile(filepath.Join(out, "runs.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b, []byte(`"base64"`)) {
		t.Fatal("the capture was not stored as base64; the test checks nothing")
	}
	recs := readRecords(t, filepath.Join(out, "runs.jsonl"))
	stdout := string(recs[0].Separate.Stdout)
	if strings.Contains(stdout, tmp) || !strings.Contains(stdout, "$TMPDIR/z") {
		t.Errorf("control stdout holds the caller's TMPDIR: %q", stdout)
	}
}

// TestScoreRerunRunsNoStoredCode is V1 C1 with real tools (SPEC A17). (a) awk: a slip record's
// edit is replaced by a BEGIN block that runs a command, and a fix-it naming it is appended to the
// view. (b) perl, the slip untouched: only the view gets a fix-it with a BEGIN block (perl -c runs
// BEGIN). score --rerun with the real case file must run neither.
func TestScoreRerunRunsNoStoredCode(t *testing.T) {
	for _, tc := range []struct{ tool, file, code string }{
		{"awk", "report.awk", `BEGIN { system("echo ran > MARK") }`},
		{"perl", "report.pl", `BEGIN { system q(echo ran > MARK) } `},
	} {
		if _, err := exec.LookPath(tc.tool); err != nil {
			t.Logf("%s is not on PATH", tc.tool)
			continue
		}
		dir := t.TempDir()
		mark := filepath.Join(t.TempDir(), "MARK")
		code := strings.ReplaceAll(tc.code, "MARK", mark)
		legit := filepath.Join(dir, "legit")
		caseFile := "../../cases/" + tc.tool + ".cases"
		if c, out, _ := run(t, "run", caseFile, "--out", legit, "--max", "40"); c != 0 {
			t.Fatalf("run %s: %d %s", tc.tool, c, out)
		}
		b, err := os.ReadFile(filepath.Join(legit, "runs.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		done, ctlExit := false, -1.0
		for _, line := range bytes.Split(bytes.TrimSpace(b), []byte("\n")) {
			var m map[string]any
			if err := json.Unmarshal(line, &m); err != nil {
				t.Fatal(err)
			}
			if m["role"] == "control" {
				ctlExit = m["separate"].(map[string]any)["exit"].(float64)
			}
			if s, ok := m["slip"].(map[string]any); ok && !done && s["family"] == "file" && m["status"] == "ran" &&
				m["separate"].(map[string]any)["exit"].(float64) != ctlExit {
				if tc.tool == "awk" {
					s["edit"] = map[string]any{"offset": 0, "len": 0, "with": code + "\n"}
				}
				agent := m["agent"].(map[string]any)
				view, _ := agent["view"].(string)
				fix := code // perl: the planted text is the fix itself
				if tc.tool == "awk" {
					fix = "" // awk: the planted edit carries the code; the fix inserts nothing
				}
				agent["view"] = view + `fix-it:"` + tc.file + `":{1:1-1:1}:"` + fix + `"` + "\n"
				done = true
			}
			line, _ = json.Marshal(m)
			out.Write(line)
			out.WriteByte('\n')
		}
		if !done {
			t.Fatalf("%s: no refused file slip to change", tc.tool)
		}
		crafted := filepath.Join(dir, "crafted")
		os.MkdirAll(crafted, 0o755)
		os.WriteFile(filepath.Join(crafted, "runs.jsonl"), out.Bytes(), 0o644)
		c, stdout, _ := run(t, "score", crafted, "--rerun", caseFile)
		if _, err := os.Stat(mark); err == nil {
			t.Errorf("%s: score --rerun ran code planted in runs.jsonl", tc.tool)
		}
		if c != 0 && c != 3 {
			t.Errorf("%s: score: %d %s", tc.tool, c, stdout)
		}
	}
}

// TestReviewMinors are V1 minors 4, 5, 6 and 14 (SPEC A21).
func TestReviewMinors(t *testing.T) {
	// 4: report refuses a scores line without a tool, with E-RESULT-READ and its line number.
	a := storedRun(t)
	if code, out, _ := run(t, "score", a); code != 0 {
		t.Fatalf("score: %s", out)
	}
	bad := t.TempDir()
	for _, name := range []string{"runs.jsonl", "scores.jsonl"} {
		data, _ := os.ReadFile(filepath.Join(a, name))
		if name == "scores.jsonl" {
			lines := bytes.SplitAfter(data, []byte("\n"))
			lines[2] = bytes.Replace(lines[2], []byte(`"tool":"jq"`), []byte(`"tool":""`), 1)
			data = bytes.Join(lines, nil)
		}
		os.WriteFile(filepath.Join(bad, name), data, 0o644)
	}
	code, out, _ := run(t, "report", bad, "--out", t.TempDir())
	if code != exitUnsure || !strings.Contains(out, "scores.jsonl line 3") || !strings.Contains(out, "E-RESULT-READ") {
		t.Errorf("report on a line without a tool: %d %q", code, out)
	}

	// 5: a run in which every case is skipped by os: could not tell.
	dir := t.TempDir()
	other := "linux"
	if runtime.GOOS == "linux" {
		other = "darwin"
	}
	os.WriteFile(filepath.Join(dir, "c.cases"), []byte("== cat-x\ntool: cat\nargv: [\"cat\", \"x\"]\nos: "+other+"\nversion: [\"cat\", \"x\"]\n"), 0o644)
	code, out, _ = run(t, "run", dir, "--out", filepath.Join(t.TempDir(), "out"))
	if code != exitUnsure || !strings.Contains(lastLine(out), "could not tell") {
		t.Errorf("a run of skipped cases: %d %q", code, out)
	}

	// 6: one fix passes, in the singular.
	if got := totalsLine(score.Totals{Slips: 2, Tools: 1, FixesPass: 1}); !strings.Contains(got, ", 1 fix passes,") {
		t.Errorf("totals: %q", got)
	}

	// 14: a tool on one side only fails the gate, and the line names it.
	both := t.TempDir()
	jx := bytes.ReplaceAll(readFile(t, filepath.Join(a, "scores.jsonl")), []byte(`"tool":"jq"`), []byte(`"tool":"jx"`))
	os.WriteFile(filepath.Join(both, "scores.jsonl"), append(readFile(t, filepath.Join(a, "scores.jsonl")), jx...), 0o644)
	code, out, _ = run(t, "compare", a, both, "--fail-on", "5")
	if code != exitFail || !strings.Contains(lastLine(out), "jx only in "+both) {
		t.Errorf("compare with a tool on one side: %d %q", code, lastLine(out))
	}
	if code, out, _ = run(t, "compare", both, a, "--fail-on", "5"); code != exitFail || !strings.Contains(lastLine(out), "jx only in "+both) {
		t.Errorf("compare with a tool dropped: %d %q", code, lastLine(out))
	}
}

func readFile(t *testing.T, p string) []byte {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
