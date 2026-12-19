package report

import (
	"context"
	"encoding/base64"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/score"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

const storedRuns = "../../testdata/runs/jq/runs.jsonl"

// jq scores the stored real run of the jq cases without reruns.
func jq(t *testing.T) ([]runner.Record, []score.Line) {
	t.Helper()
	f, err := os.Open(storedRuns)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	recs, err := score.ReadRuns(f)
	if err != nil {
		t.Fatal(err)
	}
	lines, err := score.Score(context.Background(), recs, score.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return recs, lines
}

func TestWilson(t *testing.T) {
	// Known values of the 95% Wilson interval.
	for _, tc := range []struct {
		k, n        int
		pct, lo, hi float64
		noData      bool
	}{
		{0, 0, 0, 0, 0, true},
		{0, 10, 0, 0, 27.8, false},
		{10, 10, 100, 72.2, 100, false},
		{5, 10, 50, 23.7, 76.3, false},
		{67, 73, 91.8, 83.2, 96.2, false},
	} {
		s := NewShare(tc.k, tc.n)
		if s.Pct != tc.pct || s.Lo != tc.lo || s.Hi != tc.hi || s.NoData != tc.noData {
			t.Errorf("%d/%d: %+v", tc.k, tc.n, s)
		}
	}
	if got := FormatShare(NewShare(5, 10)); got != "5/10, 50.0% (23.7–76.3)" {
		t.Errorf("FormatShare %q", got)
	}
	if got := FormatShare(NewShare(0, 0)); got != "no data" {
		t.Errorf("FormatShare %q", got)
	}
}

func TestScrubber(t *testing.T) {
	s := NewScrubber("/Users/pat")
	for in, want := range map[string]string{
		"/Users/pat/bin/jq":      "~/bin/jq",
		"at /Users/pat\n":        "at ~\n",
		"/Users/patricia/bin/jq": "/Users/patricia/bin/jq", // not at a path boundary
		`"/Users/pat"`:           `"~"`,
	} {
		if got := string(s.Scrub([]byte(in))); got != want {
			t.Errorf("Scrub(%q) = %q, want %q", in, got, want)
		}
	}
	if got := string(NewScrubber("").Scrub([]byte("/Users/pat"))); got != "/Users/pat" {
		t.Errorf("an empty home changed text: %q", got)
	}
}

// TestScrubberTemp: the caller's TMPDIR under /var/folders, in its given and /private forms, other
// /var/folders/<x>/<y>/ folders, run roots and base64 captures are all rewritten, and the result
// passes the privacy check.
func TestScrubberTemp(t *testing.T) {
	tmp := "/var/folders/q7/abc123xyz/T"
	s := NewScrubberFor("/Users/pat", tmp+"/")
	for in, want := range map[string]string{
		tmp + "/x.json":                                "$TMPDIR/x.json",
		"/private" + tmp + "/x.json":                   "$TMPDIR/x.json",
		tmp + "/slipcatch-123456/work/d.json":          "$ROOT/work/d.json",
		"/private" + tmp + "/slipcatch-9":              "$ROOT",
		"/var/folders/zz/other/T/y":                    "$TMPDIR/y",
		"/var/folders/q7/abc123xyz/C/com.apple.cache":  "$TMPDIR/../C/com.apple.cache",
		"/Users/pat/bin/jq at " + tmp + "/slipcatch-1": "~/bin/jq at $ROOT",
		"/tmp/x": "/tmp/x",
	} {
		if got := string(s.Scrub([]byte(in))); got != want {
			t.Errorf("Scrub(%q) = %q, want %q", in, got, want)
		}
	}
	// A temporary folder under /tmp on macOS also has a /private alias.
	if got := string(NewScrubberFor("", "/tmp/run7").Scrub([]byte("/private/tmp/run7/a /tmp/run7/b"))); got != "$TMPDIR/a $TMPDIR/b" {
		t.Errorf("/private/tmp alias: %q", got)
	}
	// A base64 capture is decoded, scrubbed and encoded again.
	raw := append([]byte("\xff bad byte, file /private"+tmp+"/slipcatch-42/work/d.json at /Users/pat/x"), 0xfe)
	line := []byte(`{"stderr":{"base64":"` + base64.StdEncoding.EncodeToString(raw) + `"},"tool_path":"` + tmp + `/bin/jq"}` + "\n")
	got := s.ScrubJSON(line)
	m := regexp.MustCompile(`"base64":"([^"]*)"`).FindSubmatch(got)
	if m == nil {
		t.Fatalf("no base64 left: %s", got)
	}
	dec, _ := base64.StdEncoding.DecodeString(string(m[1]))
	if !strings.Contains(string(dec), "$ROOT/work/d.json at ~/x") || dec[len(dec)-1] != 0xfe || !strings.Contains(string(got), `"$TMPDIR/bin/jq"`) {
		t.Errorf("base64 capture: %q in %s", dec, got)
	}
	// What the writer wrote passes the privacy check.
	dir := t.TempDir()
	in := "{\"a\":\"" + tmp + "/slipcatch-5/x\",\"b\":\"/private/var/folders/zz/yy/T/z\",\"c\":\"/Users/pat/q\"}\n"
	if err := s.WriteFile(filepath.Join(dir, "runs.jsonl"), []byte(in)); err != nil {
		t.Fatal(err)
	}
	if ps, err := CheckPrivate(dir, "/Users/pat"); err != nil || len(ps) != 0 {
		t.Errorf("scrubbed output fails the privacy check: %v %v", ps, err)
	}
	// The same line unscrubbed is refused.
	os.WriteFile(filepath.Join(dir, "raw.jsonl"), []byte(in), 0o644)
	if ps, _ := CheckPrivate(dir, "/Users/pat"); len(ps) != 1 {
		t.Errorf("the unscrubbed line: %v", ps)
	}
}

func TestCallerScrubberReadsTMPDIR(t *testing.T) {
	t.Setenv("TMPDIR", "/var/folders/aa/bb/T/")
	t.Setenv("HOME", "/Users/pat")
	got := string(CallerScrubber().Scrub([]byte("/private/var/folders/aa/bb/T/slipcatch-7/x /Users/pat/y")))
	if got != "$ROOT/x ~/y" {
		t.Errorf("caller scrubber: %q", got)
	}
}

func TestCheckPrivate(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "runs.jsonl"), []byte("{\"a\":\"~/bin/jq\"}\n{\"a\":\"/home/sam/x\"}\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "scores.jsonl"), []byte("{\"a\":\"/var/folders/xy/T/run\"}\n{\"b\":\"ok\"}\n"), 0o644)
	ps, err := CheckPrivate(dir, "/opt/me")
	if err != nil {
		t.Fatal(err)
	}
	if len(ps) != 2 || ps[0].Line != 2 || ps[1].Line != 1 || !strings.Contains(ps[0].Error(), CodePrivate) {
		t.Errorf("problems %v", ps)
	}
	os.WriteFile(filepath.Join(dir, "more.txt"), []byte("in /opt/me/x\n"), 0o644)
	if ps, _ := CheckPrivate(dir, "/opt/me"); len(ps) != 3 {
		t.Errorf("the caller's home was not found: %v", ps)
	}
	// The must-fail fixture.
	ps, err = CheckPrivate("../../testdata/must-fail/results-private", "/nowhere")
	if err != nil || len(ps) == 0 {
		t.Errorf("the must-fail fixture passed: %v %v", ps, err)
	}
	// The stored real run is clean.
	if ps, err := CheckPrivate(filepath.Dir(storedRuns), "/nowhere"); err != nil || len(ps) != 0 {
		t.Errorf("the stored jq run holds a private path: %v %v", ps, err)
	}
}

// TestCheckPrivateLooksInsideBase64 is R1 I7: a home path on a middle line of a capture stored as
// base64 passed the check, and so did a lower-case /users/<name>/ or /Users without a name.
func TestCheckPrivateLooksInsideBase64(t *testing.T) {
	raw := "error: bad input 000\nsee /Users/alice/projects/secret.txt \xff\nawk: 1 error\n"
	b64 := base64.StdEncoding.EncodeToString([]byte(raw))
	for name, line := range map[string]string{
		"base64":           `{"role":"slip","agent":{"view":{"base64":"` + b64 + `"}}}`,
		"lower case":       `{"head":"see /users/alice/x"}`,
		"upper var":        `{"head":"in /VAR/FOLDERS/ab/T/x"}`,
		"caller in base64": `{"view":{"base64":"` + base64.StdEncoding.EncodeToString([]byte("at /opt/me/x \xff")) + `"}}`,
	} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "runs.jsonl"), []byte("{}\n"+line+"\n"), 0o644)
		ps, err := CheckPrivate(dir, "/opt/me")
		if err != nil || len(ps) != 1 || ps[0].Line != 2 {
			t.Errorf("%s: %v %v", name, ps, err)
		}
	}
	// Shared folders belong to no one person.
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "runs.jsonl"), []byte(`{"a":"/Users/Shared/x","b":"/home/linuxbrew/.linuxbrew/bin/jq"}`+"\n"), 0o644)
	if ps, _ := CheckPrivate(dir, "/opt/me"); len(ps) != 0 {
		t.Errorf("shared folders: %v", ps)
	}
}

func TestScorecardOfRealJqRun(t *testing.T) {
	_, lines := jq(t)
	sc := Build(lines)
	if len(sc.Tools) != 1 || sc.Slips != 73 || sc.J1Note != score.J1Note || !strings.Contains(sc.J1Rule, "j1 v") {
		t.Fatalf("scorecard %+v", sc)
	}
	h := sc.Tools[0].Headline
	if h.Refused.K != 67 || h.Refused.N != 73 || h.OnStderr.N != 67 {
		t.Errorf("headline %+v", h)
	}
	// Without reruns a message with no fix keeps S5 fail (SPEC A10), so fix passes has data;
	// the three jq-from-file fixes found are not judged.
	if h.FixPasses.NoData || h.FixPasses.K != 0 || h.FixPasses.N != 64 || sc.Tools[0].NotRerun != 3 {
		t.Errorf("fix passes %+v, not rerun %d", h.FixPasses, sc.Tools[0].NotRerun)
	}
	if md := Markdown(sc); !strings.Contains(md, "jq: 3 fixes not judged because they were not rerun") {
		t.Errorf("scorecard.md does not say how many fixes were not judged")
	}
	if sc.Tools[0].J1.K != 3 || sc.Tools[0].J1.N != 67 {
		t.Errorf("J1 %+v: three jq-from-file heads say what to write", sc.Tools[0].J1)
	}
	// The placed share counts far places in n, not in k.
	far, near := 0, 0
	for _, l := range lines {
		if l.PlacedFar && l.S1.Outcome == score.Pass {
			far++
		}
		if l.PlacedInHead && l.S1.Outcome == score.Pass {
			near++
		}
	}
	if far == 0 || sc.Tools[0].PlacedFar != far || h.PlacedInHead.K != near {
		t.Errorf("placed %+v, near %d, far %d, placed_far %d", h.PlacedInHead, near, far, sc.Tools[0].PlacedFar)
	}
	md := Markdown(sc)
	for _, want := range []string{"Named or placed near the slip in the head", "Placed far", score.J1Note, sc.J1Rule, "The n of each share",
		"| Tool | J1 passes (rule j1 v1, any distance) |", "| J1 (rule j1 v1, any distance) |", "at any distance from the slip"} {
		if !strings.Contains(md, want) {
			t.Errorf("scorecard.md lacks %q", want)
		}
	}
}

// brokenPhrases are wordings that once slipped into the reports.
var brokenPhrases = regexp.MustCompile(`has does|head has neither|  +\.|[a-z]\.\.[ A-Za-z]`)

// TestWorstAndRowsGolden checks the wording of worst.md and rows.draft on the real jq run.
func TestWorstAndRowsGolden(t *testing.T) {
	recs, lines := jq(t)
	sc := Build(lines)
	ix := IndexRuns(recs)
	w := Worst(sc, lines, ix)
	rows, n := Rows(sc, lines, ix)
	for name, text := range map[string]string{"worst.md": w, "rows.draft": rows} {
		for i, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "seen:") || strings.HasPrefix(line, "+ ") ||
				strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "|") {
				continue // tool output, quoted as it is
			}
			if m := brokenPhrases.FindString(line); m != "" {
				t.Errorf("%s line %d has %q: %s", name, i+1, m, line)
			}
		}
	}
	for _, want := range []string{
		"## Accepted slips",
		"Named or placed near the slip in the head: no",
		"J1 fail: the head does not say what to write (T0).",
		"the head neither names nor places the slip; does not say what to write (T0)",
		"placed far: line ",
	} {
		if !strings.Contains(w, want) {
			t.Errorf("worst.md lacks %q", want)
		}
	}
	// The accepted section diffs the slip's stdout against the control's.
	acc := w[strings.Index(w, "## Accepted slips"):]
	if !strings.Contains(acc, "missing-operand@5") || !strings.Contains(acc, "\n- ") {
		t.Errorf("accepted section:\n%s", acc)
	}

	if !strings.HasPrefix(rows, "# DRAFTS FOR A PERSON") || n == 0 {
		t.Fatalf("rows.draft header or count %d:\n%.300s", n, rows)
	}
	ids := regexp.MustCompile(`(?m)^== (.*)$`).FindAllStringSubmatch(rows, -1)
	if len(ids) != n {
		t.Errorf("%d rows, %d IDs", n, len(ids))
	}
	idRule := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	seen := map[string]bool{}
	for _, m := range ids {
		if !idRule.MatchString(m[1]) || len(m[1]) > MaxRowID || seen[m[1]] {
			t.Errorf("row ID %q", m[1])
		}
		seen[m[1]] = true
	}
	for _, key := range []string{"\ntool: jq\n", "\ncause: TODO\n", "\nwrite: TODO\n", "\nfails:\n    ", "\nworks:\n    "} {
		if strings.Count(rows, key) != n {
			t.Errorf("rows.draft has %d of %q, want %d", strings.Count(rows, key), key, n)
		}
	}
	if !strings.Contains(rows, "\nseen: jq: Unknown option --osrt-keys\n") {
		t.Error("seen is not the head's first line")
	}
	want := 0
	for _, l := range lines {
		if l.S1.Outcome == score.Pass && l.J1.Outcome == score.Fail {
			want++
		}
	}
	if n != want {
		t.Errorf("%d rows, want %d (one per refused slip that fails J1)", n, want)
	}
}

func TestRowID(t *testing.T) {
	used := map[string]bool{}
	l := score.Line{Tool: "jq", Case: "jq-json", Slip: &slip.Slip{ID: "drop-close@3:32"}}
	if id := rowID(l, used); id != "jq-json-drop-close-3-32" {
		t.Errorf("id %q", id)
	}
	if id := rowID(l, used); id != "jq-json-drop-close-3-32-2" {
		t.Errorf("second id %q", id)
	}
	long := score.Line{Tool: "Go Fmt", Case: strings.Repeat("x", 60), Slip: &slip.Slip{ID: "flag-typo@1:2"}}
	if id := rowID(long, used); len(id) > MaxRowID || !strings.HasPrefix(id, "go-fmt-") {
		t.Errorf("long id %q", id)
	}
	if got := seenText("$ROOT/data.json:3: bad\nmore\n"); got != "/data.json:3: bad" {
		t.Errorf("seen %q", got)
	}
	if got := seenText(""); got != "TODO" {
		t.Errorf("seen %q", got)
	}
}

// TestCompareSameBase: shares are compared k of n with the same rule for n in both folders, and a
// slip that could not tell is in no n, whatever their number in each folder.
func TestCompareSameBase(t *testing.T) {
	_, lines := jq(t)
	a := Build(lines)
	// B: the same run where five refused slips could not tell (their control failed this time).
	var bl []score.Line
	unsure := 0
	for _, l := range lines {
		if l.S1.Outcome == score.Pass && unsure < 5 {
			unsure++
			l.S1.Outcome, l.S2.Outcome, l.S3.Outcome, l.S4.Outcome, l.S5.Outcome = score.Unsure, score.Unsure, score.Unsure, score.Unsure, score.Unsure
			l.S6.Outcome, l.S7.Outcome, l.S8.Outcome, l.J1.Outcome = score.Unsure, score.Unsure, score.Unsure, score.Unsure
			l.PlacedInHead, l.PlacedFar = false, false
		}
		bl = append(bl, l)
	}
	b := Build(bl)
	if b.Tools[0].CouldNotTell != 5 || a.Tools[0].CouldNotTell != 0 {
		t.Fatalf("could not tell %d %d", a.Tools[0].CouldNotTell, b.Tools[0].CouldNotTell)
	}
	ha, hb := a.Tools[0].Headline, b.Tools[0].Headline
	if hb.Refused.N != ha.Refused.N-5 || hb.Refused.K != ha.Refused.K-5 {
		t.Errorf("refused: ? slips must leave n: %+v -> %+v", ha.Refused, hb.Refused)
	}
	if hb.OnStderr.N != ha.OnStderr.N-5 {
		t.Errorf("on stderr: %+v -> %+v", ha.OnStderr, hb.OnStderr)
	}
	found := false
	for _, c := range Compare(a, b, 1) {
		if c.Share == "refused" {
			found = true
			if s := c.String(); !strings.Contains(s, "(n 73 -> 68; could not tell 0 -> 5)") {
				t.Errorf("compare line does not explain the n: %s", s)
			}
		}
	}
	if !found {
		t.Fatal("no refused change")
	}
	// A real drop: 30 refused slips become accepted.
	var cl []score.Line
	n := 0
	for _, l := range lines {
		if l.S1.Outcome == score.Pass && n < 30 {
			n++
			l.S1.Outcome = score.Fail
		}
		cl = append(cl, l)
	}
	refusedDropped := false
	for _, c := range Compare(a, Build(cl), 5) {
		if c.Dropped && c.Share == "refused" {
			refusedDropped = true
		}
	}
	if !refusedDropped {
		t.Error("a drop from 91.8% to 50.7% refused was not marked")
	}
	// Without a threshold nothing is marked.
	for _, c := range Compare(a, Build(cl), -1) {
		if c.Dropped {
			t.Errorf("marked without a threshold: %s", c)
		}
	}
	for _, name := range ShareNames {
		if Bases[name] == "" {
			t.Errorf("no base stated for %s", name)
		}
	}
}

func TestDiff(t *testing.T) {
	got := Diff("a\nb\nc\n", "a\nc\nd\n")
	if !strings.Contains(got, "- b\n") || !strings.Contains(got, "+ d\n") || strings.Index(got, "- b") > strings.Index(got, "+ d") {
		t.Errorf("diff %q", got)
	}
	if got := Diff("x\n", "x\n"); strings.Contains(got, "- ") || strings.Contains(got, "+ ") {
		t.Errorf("equal diff %q", got)
	}
}
