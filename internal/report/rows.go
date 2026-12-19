package report

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/score"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// MaxRowID is the longest row ID throwline accepts, in bytes.
const MaxRowID = 48

var nonID = regexp.MustCompile(`[^a-z0-9]+`)

// rowID returns a throwline row ID for a slip: its case and slip ID in lowercase words joined by
// hyphens, cut to MaxRowID bytes, made unique with a number.
func rowID(l score.Line, used map[string]bool) string {
	base := strings.Trim(nonID.ReplaceAllString(strings.ToLower(l.Case+"-"+l.Slip.ID), "-"), "-")
	if !strings.HasPrefix(base, l.Tool+"-") {
		base = strings.Trim(nonID.ReplaceAllString(strings.ToLower(l.Tool), "-"), "-") + "-" + base
	}
	cut := func(s string, n int) string {
		if len(s) > n {
			s = strings.TrimRight(s[:n], "-")
		}
		return s
	}
	id := cut(base, MaxRowID)
	for n := 2; used[id]; n++ {
		suffix := fmt.Sprintf("-%d", n)
		id = cut(base, MaxRowID-len(suffix)) + suffix
	}
	used[id] = true
	return id
}

// seenText returns the head's first line as throwline's seen: the parts that hold the run's root
// are cut off (a real run prints its own folder there), and white space at the ends is removed.
func seenText(head string) string {
	first, _, _ := strings.Cut(head, "\n")
	first = strings.TrimSuffix(first, "\r")
	if strings.Contains(first, "$ROOT") {
		longest := ""
		for _, part := range strings.Split(first, "$ROOT") {
			if len(strings.TrimSpace(part)) > len(longest) {
				longest = strings.TrimSpace(part)
			}
		}
		first = longest
	}
	first = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, first)
	first = strings.TrimSpace(first)
	if first == "" {
		return "TODO"
	}
	return first
}

// setup returns the script lines that recreate a fixture in the working folder, with the slip-file
// replaced by file when file is not nil.
func setup(fixture []runner.FixtureFile, slipFile string, file []byte) ([]string, bool) {
	var out []string
	dirs := map[string]bool{}
	for _, f := range fixture {
		data := []byte(f.Data)
		if f.Path == slipFile && file != nil {
			data = file
		}
		if !utf8.Valid(data) || strings.ContainsRune(string(data), '\r') {
			return nil, false
		}
		if d := path.Dir(f.Path); d != "." && !dirs[d] {
			dirs[d] = true
			out = append(out, "mkdir -p "+ShellQuote(d))
		}
		quoted := ShellQuote(string(data))
		if string(data) == "" {
			quoted = "''"
		}
		out = append(out, "printf '%s' "+quoted+" > "+ShellQuote(f.Path))
	}
	return out, true
}

// block indents a script by four spaces for a throwline block.
func block(lines []string) string {
	var b strings.Builder
	for _, l := range lines {
		for _, ll := range strings.Split(l, "\n") {
			if ll == "" {
				b.WriteString("\n")
			} else {
				b.WriteString("    " + ll + "\n")
			}
		}
	}
	return b.String()
}

// Rows returns rows.draft: one draft row in throwline's format for each refused slip whose head
// fails J1 (it neither names nor places the slip, or does not say what to write). seen comes from
// the head; fails and works run the slipped and the original argv on the case's fixture; cause and
// write are TODO for a person. It also returns the number of rows.
func Rows(sc Scorecard, lines []score.Line, ix Runs) (string, int) {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	p("# DRAFTS FOR A PERSON, not rows yet. Written by slipcatch report (lab %s, %s/%s).\n", sc.Lab, sc.OS, sc.Arch)
	p("# Each row is a refused slip whose head failed J1 (rule %s, %s).\n", sc.J1Rule, sc.J1Note)
	p("# To use one: check seen against a real run, write cause and write in place of TODO, make sure\n")
	p("# the tool's own message does not already say what to write, then move it into throwline's hints/.\n")
	sorted := append([]score.Line(nil), lines...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Tool != sorted[j].Tool {
			return sorted[i].Tool < sorted[j].Tool
		}
		return false
	})
	used := map[string]bool{}
	n := 0
	for _, l := range sorted {
		if l.S1.Outcome != score.Pass || l.J1.Outcome != score.Fail || l.Slip == nil {
			continue
		}
		ctl := ix.Control(l.Case)
		if ctl == nil {
			continue
		}
		var slipped []byte
		var orig []byte
		slipFile := ""
		if l.Slip.Family == slip.FamilyFile {
			slipFile = l.Slip.Place.File
			for _, f := range ctl.Fixture {
				if f.Path == slipFile {
					orig = f.Data
				}
			}
			if orig == nil {
				continue
			}
			slipped = l.Slip.Apply(orig)
		}
		failsSetup, ok1 := setup(ctl.Fixture, slipFile, slipped)
		worksSetup, ok2 := setup(ctl.Fixture, slipFile, nil)
		n++
		p("\n== %s\n", rowID(l, used))
		p("# slip %s in case %s: %q to %q; J1: %s\n", l.Slip.Kind, l.Case, l.Slip.Original, l.Slip.Slipped, l.J1.Why)
		p("tool: %s\n", l.Tool)
		p("os: %s\n", l.OS)
		p("seen: %s\n", seenText(l.Head))
		p("cause: TODO\n")
		p("write: TODO\n")
		if !ok1 || !ok2 {
			p("# TODO: the fixture is not plain UTF-8 text; write its setup by hand.\n")
		}
		p("fails:\n%s", block(append(failsSetup, ShellLine(l.Argv))))
		p("works:\n%s", block(append(worksSetup, ShellLine(l.ControlArgv))))
	}
	if n == 0 {
		p("\n# No slip failed J1.\n")
	}
	return b.String(), n
}
