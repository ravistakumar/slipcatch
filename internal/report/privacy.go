// Package report turns scored runs into slipcatch's results files (SPEC section 7): the scorecard
// as JSON and Markdown, the worst messages, draft rows in throwline's format, and the comparison of
// two results folders. It also holds the results-privacy rules of amendment A5: the writer that
// rewrites the caller's TMPDIR, run roots and HOME, and the check that refuses a folder that still holds a private
// path.
package report

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// CodePrivate is the problem code of a results folder that holds a private path.
const CodePrivate = "E-RESULT-PRIVATE"

// A Scrubber rewrites private paths in everything written to a results folder (A5): the caller's
// temporary folder becomes $TMPDIR (also its resolved form, its /private alias on macOS, and any
// other macOS per-user folder /var/folders/<x>/<y>/), a run root under it becomes $ROOT, and the
// caller's HOME becomes ~. The runner already writes the root as $ROOT in every capture; the
// scrubber catches a root that reaches a record another way, such as an error detail.
type Scrubber struct {
	tmps  []string // TMPDIR as given, resolved and aliased, longest first
	homes []string // HOME as given and with links resolved, longest first
}

// NewScrubber returns a scrubber for the home folder home ("" or "/" scrubs no home). It also
// rewrites /var/folders/ paths and run roots.
func NewScrubber(home string) Scrubber { return NewScrubberFor(home, "") }

// NewScrubberFor returns a scrubber for the home folder home and the temporary folder tmp.
func NewScrubberFor(home, tmp string) Scrubber {
	return Scrubber{homes: forms(home, false), tmps: forms(tmp, true)}
}

// forms returns p as given and with links resolved, and for a temporary folder its macOS
// /private alias both ways; longest first. "" and "/" give none.
func forms(p string, alias bool) []string {
	p = strings.TrimRight(p, "/")
	if p == "" {
		return nil
	}
	var out []string
	add := func(s string) {
		s = strings.TrimRight(s, "/")
		if s != "" && !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	add(p)
	if real, err := filepath.EvalSymlinks(p); err == nil {
		add(real)
	}
	if alias {
		for _, s := range slices.Clone(out) {
			for _, top := range []string{"/var/", "/tmp/"} {
				if strings.HasPrefix(s+"/", top) {
					add("/private" + s)
				}
				if strings.HasPrefix(s+"/", "/private"+top) {
					add(strings.TrimPrefix(s, "/private"))
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return len(out[i]) > len(out[j]) })
	return out
}

// CallerScrubber returns the scrubber for this process's HOME and TMPDIR (os.TempDir when TMPDIR
// is not set).
func CallerScrubber() Scrubber {
	tmp := os.Getenv("TMPDIR")
	if tmp == "" {
		tmp = os.TempDir()
	}
	return NewScrubberFor(os.Getenv("HOME"), tmp)
}

var (
	// macTemp is a macOS per-user folder; its T/ is the user's TMPDIR, its other folders sit beside.
	macTemp = regexp.MustCompile(`(?:/private)?/var/folders/[^/\s"'` + "`" + `]+/[^/\s"'` + "`" + `]+(/T)?`)
	// runRoot is a run root the runner made under the temporary folder.
	runRoot = regexp.MustCompile(`\$TMPDIR/slipcatch-[0-9]+`)
	// base64Text is a capture runs.jsonl stores as base64 because it is not UTF-8.
	base64Text = regexp.MustCompile(`\{"base64":"([A-Za-z0-9+/=]*)"\}`)
)

// Scrub returns b with private paths rewritten. A path counts only as a whole path prefix:
// "/Users/al" is not replaced inside "/Users/alice".
func (s Scrubber) Scrub(b []byte) []byte {
	for _, t := range s.tmps {
		b = replacePrefix(b, t, "$TMPDIR")
	}
	b = macTemp.ReplaceAllFunc(b, func(m []byte) []byte {
		if bytes.HasSuffix(m, []byte("/T")) {
			return []byte("$TMPDIR")
		}
		return []byte("$TMPDIR/..")
	})
	b = runRoot.ReplaceAllLiteral(b, []byte("$ROOT"))
	for _, h := range s.homes {
		b = replacePrefix(b, h, "~")
	}
	return b
}

// ScrubJSON scrubs a JSON-lines file: the text as Scrub does, and inside each {"base64": ...}
// capture too, by decoding it, scrubbing the bytes and encoding them again.
func (s Scrubber) ScrubJSON(b []byte) []byte {
	b = base64Text.ReplaceAllFunc(b, func(m []byte) []byte {
		enc := base64Text.FindSubmatch(m)[1]
		raw, err := base64.StdEncoding.DecodeString(string(enc))
		if err != nil {
			return m
		}
		return []byte(`{"base64":"` + base64.StdEncoding.EncodeToString(s.Scrub(raw)) + `"}`)
	})
	return s.Scrub(b)
}

// replacePrefix replaces the path p with to wherever p ends at a path boundary.
func replacePrefix(b []byte, p, to string) []byte {
	pb := []byte(p)
	var out []byte
	rest := b
	for {
		i := bytes.Index(rest, pb)
		if i < 0 {
			return append(out, rest...)
		}
		after := i + len(pb)
		if after < len(rest) && pathByte(rest[after]) {
			out = append(out, rest[:after]...)
			rest = rest[after:]
			continue
		}
		out = append(out, rest[:i]...)
		out = append(out, to...)
		rest = rest[after:]
	}
}

func pathByte(c byte) bool {
	return c == '.' || c == '-' || c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

// WriteFile writes data, scrubbed, to path. A .jsonl file has its base64 captures scrubbed too.
func (s Scrubber) WriteFile(path string, data []byte) error {
	if strings.HasSuffix(path, ".jsonl") {
		return os.WriteFile(path, s.ScrubJSON(data), 0o644)
	}
	return os.WriteFile(path, s.Scrub(data), 0o644)
}

// privateRes are the paths a results folder must not hold (A5): a home folder under /Users or
// /home, and the per-user temporary folders of macOS.
// Letter case is ignored, as macOS file systems ignore it.
var privateRes = []*regexp.Regexp{
	regexp.MustCompile(`(?i)/Users/[^/\s"'` + "`" + `]+/`),
	regexp.MustCompile(`(?i)/home/[^/\s"'` + "`" + `]+/`),
	regexp.MustCompile(`(?i)/var/folders/`),
}

// publicHomes are folders under /Users or /home that belong to no one person.
var publicHomes = regexp.MustCompile(`(?i)^/(Users/Shared|home/linuxbrew)/$`)

// privateIn returns the first private path in b, or "".
func privateIn(b []byte, holdsHome func([]byte) bool) string {
	if holdsHome(b) {
		return "the caller's HOME"
	}
	for _, re := range privateRes {
		for _, m := range re.FindAll(b, -1) {
			if !publicHomes.Match(m) {
				return string(m)
			}
		}
	}
	return ""
}

// A Problem is one private path found in a results folder.
type Problem struct {
	File string
	Line int
	What string
}

// Error returns the problem as one line, remedy first.
func (p Problem) Error() string {
	return fmt.Sprintf("%s:%d: remove the private path %s from this results folder (rerun on a clean machine or edit it out) [%s]", p.File, p.Line, p.What, CodePrivate)
}

// CheckPrivate returns every line of the files in dir that holds the caller's HOME (home), a path
// under /Users/<name>/ or /home/<name>/, or /var/folders/. It reads the files directly in dir and
// in its folders.
func CheckPrivate(dir, home string) ([]Problem, error) {
	home = strings.TrimRight(home, "/")
	homes := forms(home, false)
	holdsHome := func(line []byte) bool {
		for _, h := range homes {
			if !bytes.Equal(replacePrefix(line, h, "~"), line) {
				return true
			}
		}
		return false
	}
	var out []Problem
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		for i, line := range bytes.Split(data, []byte("\n")) {
			what := privateIn(line, holdsHome)
			// Captures that are not UTF-8 are stored as base64: look inside them too (SPEC A15).
			for _, m := range base64Text.FindAllSubmatch(line, -1) {
				if what != "" {
					break
				}
				if raw, err := base64.StdEncoding.DecodeString(string(m[1])); err == nil {
					if w := privateIn(raw, holdsHome); w != "" {
						what = w + " (inside a base64 capture)"
					}
				}
			}
			if what != "" {
				out = append(out, Problem{File: filepath.ToSlash(rel), Line: i + 1, What: what})
			}
		}
		return nil
	})
	return out, err
}
