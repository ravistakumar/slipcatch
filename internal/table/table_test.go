package table

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/report"
	"github.com/ravistakumar/slipcatch/internal/score"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// The fixture under testdata/results is two real run folders, made on macOS with
//
//	slipcatch run cases/jq.cases --out DIR --max 4 && slipcatch report DIR
//	slipcatch run cases/awk.cases --out DIR --max 2 && slipcatch report DIR
//
// keeping runs.jsonl, scores.jsonl and scorecard.json. The golden pages under testdata/golden are
// what slipcatch table makes of them; go test ./internal/table -update rewrites them.
var update = flag.Bool("update", false, "rewrite the golden files under testdata/golden")

const fixture = "testdata/results"

func load(t *testing.T, paths ...string) []*Entry {
	t.Helper()
	es, err := Load(paths)
	if err != nil {
		t.Fatal(err)
	}
	return es
}

func TestGolden(t *testing.T) {
	files := Files(load(t, fixture))
	golden := filepath.Join("testdata", "golden")
	if *update {
		if err := os.RemoveAll(golden); err != nil {
			t.Fatal(err)
		}
		if err := Write(golden, files); err != nil {
			t.Fatal(err)
		}
	}
	stale, err := Stale(golden, files)
	if err != nil {
		t.Fatal(err)
	}
	if len(stale) > 0 {
		t.Fatalf("golden files differ: %v; run go test ./internal/table -update and read the diff", stale)
	}
	want := []string{"docs/table.json", "docs/table.md", "docs/tools/awk.md", "docs/tools/jq.md"}
	if got := sortedKeys(files); !slices.Equal(got, want) {
		t.Fatalf("files %v, want %v", got, want)
	}
}

// The same results give the same bytes, however the folders are named on the command line.
func TestByteStable(t *testing.T) {
	a := Files(load(t, fixture))
	b := Files(load(t, "./"+fixture+"/", fixture+"/darwin/jq"))
	c := Files(load(t, fixture+"/darwin/jq", fixture+"/darwin/awk"))
	for _, other := range []map[string][]byte{b, c} {
		if len(other) != len(a) {
			t.Fatalf("%d files, want %d", len(other), len(a))
		}
		for p := range a {
			if !bytes.Equal(a[p], other[p]) {
				t.Errorf("%s differs between two loads of the same results", p)
			}
		}
	}
}

// The figures are report.Build's, so a page and its folder's scorecard.json agree.
func TestFiguresMatchScorecard(t *testing.T) {
	es := load(t, fixture)
	for _, e := range es {
		data, err := os.ReadFile(filepath.Join(fixture, e.OS, e.Tool, ScorecardFile))
		if err != nil {
			t.Fatal(err)
		}
		var sc report.Scorecard
		if err := json.Unmarshal(data, &sc); err != nil {
			t.Fatal(err)
		}
		if len(sc.Tools) != 1 {
			t.Fatalf("%s: %d tools in the scorecard", e.Tool, len(sc.Tools))
		}
		want := sc.Tools[0]
		if e.Figures.Headline != want.Headline || e.Figures.J1 != want.J1 || e.Figures.Scores != want.Scores ||
			e.Figures.Slips != want.Slips || e.Figures.Accepted != want.Accepted || e.Figures.CouldNotTell != want.CouldNotTell {
			t.Errorf("%s: figures %+v, scorecard %+v", e.Tool, e.Figures, want.Group)
		}
		if !slices.Equal(e.ToolVersion, want.Versions) || !slices.Equal(e.Cases, want.Cases) {
			t.Errorf("%s: versions %v cases %v, scorecard %v %v", e.Tool, e.ToolVersion, e.Cases, want.Versions, want.Cases)
		}
	}
}

func TestToolPageStatesTheRun(t *testing.T) {
	page := string(Files(load(t, fixture))["docs/tools/jq.md"])
	for _, want := range []string{
		"# How jq's error messages score for coding agents\n",
		"| Tool version | `jq-1.7.1-apple` |",
		"| System | macOS (darwin/arm64) |",
		"| Date | not recorded |",
		"| slipcatch version | 0.1.0-dev |",
		"| Rule versions | places v1, suggestions v1, s7 v1, j1 v1 |",
		"[method](../method.md)",
		"### Mechanical scores",
		"| S1 Refused | 12/16, 75.0% (50.5–89.8) |",
		"### Judged by rule",
		"| J1 Head says what to write | 0/12, 0.0% (0.0–24.2) | j1 v1, suggestions v1, places v1, not yet checked against human labels |",
		"### Worst messages",
		"```text\njq: Unknown option --raw-uotput\n",
		"### Accepted slips",
		"| `jq-args` | `missing-operand@5` |",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the jq page lacks %q", want)
		}
	}
	// J1 must not sit among the mechanical shares (P3).
	mech := page[strings.Index(page, "### Mechanical scores"):strings.Index(page, "### Judged by rule")]
	if strings.Contains(mech, "J1") {
		t.Errorf("J1 is in the mechanical section:\n%s", mech)
	}
}

func TestWorstAndAccepted(t *testing.T) {
	for _, e := range load(t, fixture) {
		if len(e.Worst) > WorstShown {
			t.Errorf("%s: %d worst messages, at most %d", e.Tool, len(e.Worst), WorstShown)
		}
		seen := map[string]bool{}
		for _, m := range e.Worst {
			if seen[m.Head] {
				t.Errorf("%s: head quoted twice: %q", e.Tool, m.Head)
			}
			seen[m.Head] = true
			if len(m.Fails) == 0 || len(m.Slips) == 0 {
				t.Errorf("%s: a quoted message with no failed score or no slip: %+v", e.Tool, m)
			}
		}
		if len(e.Accepted) != e.Figures.Accepted {
			t.Errorf("%s: %d accepted slips listed, scorecard counts %d", e.Tool, len(e.Accepted), e.Figures.Accepted)
		}
	}
}

// worst ranks with the order worst.md uses and shows each head once, under its worst slip.
func TestWorstOrderAndMerge(t *testing.T) {
	n := func(i int) *int { return &i }
	line := func(c, id, head, j1 string, placed bool, noise int) score.Line {
		l := score.Line{Case: c, Head: head, PlacedInHead: placed}
		l.Slip = slipOf(id)
		l.S1.Outcome, l.J1.Outcome, l.S8.Outcome, l.S8.NoiseBytes = score.Pass, j1, score.Pass, n(noise)
		l.S2.Outcome, l.S5.Outcome = score.Pass, score.Pass
		return l
	}
	lines := []score.Line{
		line("c", "a", "fine", score.Pass, true, 0),       // fails nothing: never quoted
		line("c", "b", "same", score.Pass, false, 0),      // S3/S4 only
		line("c", "c", "j1 fails", score.Fail, true, 0),   // J1 first
		line("c", "d", "same", score.Fail, false, 5),      // J1 and S3/S4: the worst
		line("c", "e", "noisy", score.Pass, false, 90),    // S3/S4, more noise than "same"'s other slip
		line("c", "f", "j1 fails", score.Fail, true, 0),   // same head as c
		line("c", "g", "accepted", score.Fail, false, 99), // made accepted below
	}
	lines[6].S1.Outcome = score.Fail
	got := worst(lines)
	var heads []string
	for _, m := range got {
		heads = append(heads, m.Head)
	}
	if want := []string{"same", "j1 fails", "noisy"}; !slices.Equal(heads, want) {
		t.Fatalf("heads %q, want %q", heads, want)
	}
	if want := []string{"c d", "c b"}; !slices.Equal(got[0].Slips, want) {
		t.Errorf("slips of the merged head %q, want %q", got[0].Slips, want)
	}
	if want := []string{"J1", "S3/S4"}; !slices.Equal(got[0].Fails, want) {
		t.Errorf("fails %q, want %q", got[0].Fails, want)
	}
}

// copyFixture copies the fixture's folders to a new temporary folder, editing each scores.jsonl
// with edit.
func copyFixture(t *testing.T, edit func(rel string, data []byte) []byte) string {
	t.Helper()
	dst := t.TempDir()
	err := filepath.WalkDir(fixture, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(fixture, p)
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if edit != nil {
			data = edit(filepath.ToSlash(rel), data)
		}
		out := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		return os.WriteFile(out, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
	return dst
}

func problemCode(err error) string {
	var p *Problem
	if errors.As(err, &p) {
		return p.Code
	}
	return ""
}

// One row per tool and system, sorted by tool, then by GOOS; each tool page has one section per system.
func TestTwoSystems(t *testing.T) {
	linux := copyFixture(t, func(rel string, data []byte) []byte {
		if strings.HasSuffix(rel, ScoresFile) {
			return bytes.ReplaceAll(data, []byte(`"os":"darwin"`), []byte(`"os":"linux"`))
		}
		return data
	})
	es := load(t, fixture, linux)
	var keys []string
	for _, e := range es {
		keys = append(keys, e.Tool+"/"+e.OS)
	}
	if want := []string{"awk/darwin", "awk/linux", "jq/darwin", "jq/linux"}; !slices.Equal(keys, want) {
		t.Fatalf("rows %v, want %v", keys, want)
	}
	files := Files(es)
	page := string(files["docs/tools/jq.md"])
	if i, j := strings.Index(page, "\n## macOS\n"), strings.Index(page, "\n## Linux\n"); i < 0 || j < 0 || i > j {
		t.Errorf("the jq page should have a macOS (darwin) and a Linux section, in that order")
	}
	tbl := string(files["docs/table.md"])
	var rows []string
	for _, l := range strings.Split(tbl, "\n") {
		if strings.HasPrefix(l, "| [") {
			f := strings.Split(l, " | ")
			rows = append(rows, f[0]+" | "+f[1])
		}
	}
	want := []string{
		"| [awk](tools/awk.md#macos) | macOS", "| [awk](tools/awk.md#linux) | Linux",
		"| [jq](tools/jq.md#macos) | macOS", "| [jq](tools/jq.md#linux) | Linux",
	}
	if !slices.Equal(rows, want) {
		t.Errorf("table rows %q, want %q", rows, want)
	}
}

func TestDateIsTheRunsRecordedDate(t *testing.T) {
	dir := copyFixture(t, func(rel string, data []byte) []byte {
		if rel == "darwin/jq/"+ScorecardFile {
			return bytes.Replace(data, []byte("{\n"), []byte("{\n  \"date\": \"2026-12-19\",\n"), 1)
		}
		return data
	})
	files := Files(load(t, dir))
	if !bytes.Contains(files["docs/tools/jq.md"], []byte("| Date | 2026-12-19 |")) {
		t.Errorf("the jq page does not show the scorecard's date")
	}
	if !bytes.Contains(files["docs/tools/awk.md"], []byte("| Date | not recorded |")) {
		t.Errorf("the awk page should say its date is not recorded")
	}
}

func TestProblems(t *testing.T) {
	t.Run("no results", func(t *testing.T) {
		_, err := Load([]string{t.TempDir()})
		if problemCode(err) != CodeNoResults {
			t.Errorf("got %v, want %s", err, CodeNoResults)
		}
	})
	t.Run("missing folder", func(t *testing.T) {
		_, err := Load([]string{filepath.Join(t.TempDir(), "nope")})
		if !errors.Is(err, os.ErrNotExist) {
			t.Errorf("got %v, want a not-exist error", err)
		}
	})
	t.Run("runs but no scores", func(t *testing.T) {
		dir := copyFixture(t, nil)
		if err := os.Remove(filepath.Join(dir, "darwin", "awk", ScoresFile)); err != nil {
			t.Fatal(err)
		}
		_, err := Load([]string{dir})
		if problemCode(err) != CodeNoScores {
			t.Errorf("got %v, want %s", err, CodeNoScores)
		}
	})
	t.Run("same tool and system twice", func(t *testing.T) {
		_, err := Load([]string{fixture, copyFixture(t, nil)})
		if problemCode(err) != CodeTwice {
			t.Errorf("got %v, want %s", err, CodeTwice)
		}
	})
	t.Run("unsafe tool name", func(t *testing.T) {
		dir := copyFixture(t, func(rel string, data []byte) []byte {
			return bytes.ReplaceAll(data, []byte(`"tool":"awk"`), []byte(`"tool":"../awk"`))
		})
		_, err := Load([]string{dir})
		if problemCode(err) != CodeName {
			t.Errorf("got %v, want %s", err, CodeName)
		}
	})
	t.Run("not a scores line", func(t *testing.T) {
		dir := copyFixture(t, func(rel string, data []byte) []byte {
			if strings.HasSuffix(rel, ScoresFile) {
				return append(data, "{not json\n"...)
			}
			return data
		})
		_, err := Load([]string{dir})
		if problemCode(err) != CodeRead {
			t.Errorf("got %v, want %s", err, CodeRead)
		}
	})
}

func TestPrivatePathsAreRefused(t *testing.T) {
	if err := CheckPrivate(Files(load(t, fixture)), "/nowhere/home"); err != nil {
		t.Fatalf("the fixture is clean, got %v", err)
	}
	for name, inject := range map[string]string{
		"users":       "/Users/someone/work/x",
		"home":        "/home/someone/x",
		"var folders": "/var/folders/ab/T/x",
		"caller home": "/opt/me/x",
	} {
		t.Run(name, func(t *testing.T) {
			dir := copyFixture(t, func(rel string, data []byte) []byte {
				if strings.HasSuffix(rel, "jq/"+ScoresFile) {
					return bytes.ReplaceAll(data, []byte(`"head":"jq: Unknown option`), []byte(`"head":"`+inject+` jq: Unknown option`))
				}
				return data
			})
			err := CheckPrivate(Files(load(t, dir)), "/opt/me")
			if problemCode(err) != CodePrivate {
				t.Errorf("got %v, want %s", err, CodePrivate)
			}
		})
	}
}

func TestWriteAndStale(t *testing.T) {
	files := Files(load(t, fixture))
	dir := t.TempDir()
	stale, err := Stale(dir, files)
	if err != nil || len(stale) != len(files) {
		t.Fatalf("an empty folder: stale %v, %v; want all %d files", stale, err, len(files))
	}
	if err := Write(dir, files); err != nil {
		t.Fatal(err)
	}
	if stale, err := Stale(dir, files); err != nil || len(stale) != 0 {
		t.Fatalf("after Write: stale %v, %v", stale, err)
	}
	// A changed page, a generated page for a tool that is gone, and a page a person wrote.
	jq := filepath.Join(dir, "docs", "tools", "jq.md")
	if err := os.WriteFile(jq, append(files["docs/tools/jq.md"], '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(dir, "docs", "tools", "gone.md")
	if err := os.WriteFile(gone, []byte(marker+" old -->\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mine := filepath.Join(dir, "docs", "tools", "notes.md")
	if err := os.WriteFile(mine, []byte("# notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	stale, err = Stale(dir, files)
	if want := []string{"docs/tools/gone.md", "docs/tools/jq.md"}; err != nil || !slices.Equal(stale, want) {
		t.Fatalf("stale %v, %v; want %v", stale, err, want)
	}
	if err := Write(dir, files); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(gone); !os.IsNotExist(err) {
		t.Errorf("Write left the page of a tool that is gone")
	}
	if _, err := os.Stat(mine); err != nil {
		t.Errorf("Write removed a page a person wrote: %v", err)
	}
	if stale, err := Stale(dir, files); err != nil || len(stale) != 0 {
		t.Fatalf("after the second Write: stale %v, %v", stale, err)
	}
}

func TestMarkdownHelpers(t *testing.T) {
	for in, want := range map[string]string{
		"a":       "`a`",
		"a`b":     "``a`b``",
		"`a":      "`` `a ``",
		"":        "` `",
		"a\nb":    "`a b`",
		"a | b":   "`a | b`",
		" both ":  "`  both  `",
		"x``y`":   "``` x``y` ```",
		"--sort":  "`--sort`",
		"$ROOT/a": "`$ROOT/a`",
	} {
		if got := codeSpan(in); got != want {
			t.Errorf("codeSpan(%q) = %q, want %q", in, got, want)
		}
	}
	var b strings.Builder
	fence(&b, "text", "a\n```\nb")
	if want := "````text\na\n```\nb\n````\n\n"; b.String() != want {
		t.Errorf("fence = %q, want %q", b.String(), want)
	}
	if got := cell(prose("a|b *c* [d]")); got != `a\|b \*c\* \[d\]` {
		t.Errorf("cell(prose) = %q", got)
	}
}

func slipOf(id string) *slip.Slip {
	return &slip.Slip{Case: "c", ID: id, Kind: "flag-typo", Family: slip.FamilyArg, Original: "--ab", Slipped: "--ba"}
}

func TestRebase(t *testing.T) {
	abs, err := filepath.Abs(fixture)
	if err != nil {
		t.Fatal(err)
	}
	var pages [][]byte
	for _, p := range []string{fixture, "./" + fixture, abs} {
		es := load(t, p)
		Rebase(es, "testdata")
		if got := es[1].Folders; !slices.Equal(got, []string{"results/darwin/jq"}) {
			t.Errorf("loaded as %s: folders %v, want [results/darwin/jq]", p, got)
		}
		pages = append(pages, Files(es)["docs/tools/jq.md"])
	}
	if !bytes.Equal(pages[0], pages[1]) || !bytes.Equal(pages[0], pages[2]) {
		t.Errorf("the page depends on how the results folder was named")
	}
	es := load(t, fixture)
	Rebase(es, filepath.Join("testdata", "golden"))
	if got := es[1].Folders; !slices.Equal(got, []string{fixture + "/darwin/jq"}) {
		t.Errorf("a folder outside the base: %v, want it as given", got)
	}
}
