package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tableFixture is the table package's fixture: two real results folders.
const tableFixture = "../table/testdata/results"

// runTable calls tableCmd as "slipcatch table ARGS" would, before it is in the commands list.
func runTable(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	e := Env{Stdout: &out, Stderr: &errb}
	code = tableCmd(&e, args)
	return code, out.String(), errb.String()
}

func lastOf(s string) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	return lines[len(lines)-1]
}

func TestTableWritesAndChecks(t *testing.T) {
	dir := t.TempDir()
	code, out, _ := runTable(t, tableFixture, "--out", dir)
	if want := "slipcatch: wrote 4 files under " + dir + " for 2 tools, 2 rows (one per tool and system)"; code != exitOK || lastOf(out) != want {
		t.Fatalf("write: exit %d, last line %q; want 0 and %q", code, lastOf(out), want)
	}
	for _, p := range []string{"docs/table.md", "docs/table.json", "docs/tools/jq.md", "docs/tools/awk.md"} {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			t.Errorf("not written: %s", p)
		}
	}
	code, out, _ = runTable(t, "--check", tableFixture, "--out", dir)
	if code != exitOK || !strings.HasPrefix(lastOf(out), "slipcatch: the table pages under "+dir+" are current") {
		t.Fatalf("check after write: exit %d, last line %q", code, lastOf(out))
	}

	page := filepath.Join(dir, "docs", "tools", "jq.md")
	if err := os.WriteFile(page, []byte("edited by hand\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ = runTable(t, tableFixture, "--out", dir, "--check")
	if code != exitUnsure || !strings.Contains(out, "stale: docs/tools/jq.md\n") ||
		!strings.HasPrefix(lastOf(out), "slipcatch: the table pages under "+dir+" are stale (1 file); run slipcatch table ") {
		t.Fatalf("check after an edit: exit %d, output %q", code, out)
	}
	if got, _ := os.ReadFile(page); string(got) != "edited by hand\n" {
		t.Errorf("--check wrote a page")
	}
}

func TestTableRefusals(t *testing.T) {
	empty := t.TempDir()
	runsOnly := t.TempDir()
	if err := os.WriteFile(filepath.Join(runsOnly, "runs.jsonl"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		args []string
		code int
		last string // prefix of the last line, on stdout for exit 3 and stderr for exit 2
	}{
		{"no results", []string{"--out", empty}, exitUsage, "slipcatch table: name the results folders"},
		{"no out", []string{tableFixture}, exitUsage, "slipcatch table: add --out DIR"},
		{"bad flag", []string{tableFixture, "--out", empty, "--frob"}, exitUsage, "slipcatch table: flag provided but not defined"},
		{"missing folder", []string{filepath.Join(empty, "nope"), "--out", empty}, exitUsage, "slipcatch table: name results folders that exist"},
		{"nothing scored", []string{empty, "--out", empty}, exitUnsure, "slipcatch: no table pages written"},
		{"runs not scored", []string{runsOnly, "--out", empty}, exitUnsure, "slipcatch: no table pages written"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out, errs := runTable(t, c.args...)
			text := out
			if c.code == exitUsage {
				text = errs
			}
			if code != c.code || !strings.HasPrefix(lastOf(text), c.last) {
				t.Errorf("exit %d, last line %q; want %d and %q", code, lastOf(text), c.code, c.last)
			}
		})
	}
	if _, err := os.Stat(filepath.Join(empty, "docs")); !os.IsNotExist(err) {
		t.Errorf("a refused table wrote under --out")
	}
}

// copyTableFixture copies the fixture's two results folders to dir/results, passing each
// scores.jsonl through edit when it is not nil.
func copyTableFixture(t *testing.T, dir string, edit func([]byte) []byte) {
	t.Helper()
	for _, tool := range []string{"jq", "awk"} {
		src := filepath.Join(tableFixture, "darwin", tool)
		dst := filepath.Join(dir, "results", "darwin", tool)
		if err := os.MkdirAll(dst, 0o755); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"runs.jsonl", "scores.jsonl", "scorecard.json"} {
			data, err := os.ReadFile(filepath.Join(src, f))
			if err != nil {
				t.Fatal(err)
			}
			if f == "scores.jsonl" && edit != nil {
				data = edit(data)
			}
			if err := os.WriteFile(filepath.Join(dst, f), data, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
}

// The pages name the results folders relative to --out, however they were given.
func TestTableNamesFoldersRelativeToOut(t *testing.T) {
	dir := t.TempDir()
	copyTableFixture(t, dir, nil)
	if code, out, _ := runTable(t, filepath.Join(dir, "results"), "--out", dir); code != exitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	page, err := os.ReadFile(filepath.Join(dir, "docs", "tools", "jq.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(page, []byte("| Results | `results/darwin/jq` |")) {
		t.Errorf("the jq page does not name its results folder relative to --out")
	}
}

// A page that would quote a private path is refused, and nothing is written (SPEC A5).
func TestTableRefusesPrivatePaths(t *testing.T) {
	dir := t.TempDir()
	copyTableFixture(t, dir, func(b []byte) []byte {
		return bytes.ReplaceAll(b, []byte(`"head":"jq: Unknown option`), []byte(`"head":"/Users/someone/bin/jq: Unknown option`))
	})
	code, out, _ := runTable(t, filepath.Join(dir, "results"), "--out", dir)
	if want := "slipcatch: no table pages written; a page would quote a private path"; code != exitUnsure || lastOf(out) != want ||
		!strings.Contains(out, "[E-RESULT-PRIVATE]") {
		t.Fatalf("exit %d, output %q; want 3 and %q", code, out, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "docs")); !os.IsNotExist(err) {
		t.Errorf("a refused table wrote under --out")
	}
}
