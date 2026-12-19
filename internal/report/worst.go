package report

import (
	"fmt"
	"sort"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/score"
)

// WorstPerTool is the most refused slips worst.md shows for each tool.
const WorstPerTool = 5

// Runs indexes the records of runs.jsonl: controls by case, slips by case and slip ID.
type Runs struct {
	controls map[string]*runner.Record
	slips    map[string]*runner.Record
}

// IndexRuns indexes recs.
func IndexRuns(recs []runner.Record) Runs {
	ix := Runs{controls: map[string]*runner.Record{}, slips: map[string]*runner.Record{}}
	for i := range recs {
		r := &recs[i]
		switch {
		case r.Role == runner.RoleControl:
			if ix.controls[r.Case] == nil {
				ix.controls[r.Case] = r
			}
		case r.Slip != nil:
			ix.slips[r.Case+"\x00"+r.Slip.ID] = r
		}
	}
	return ix
}

// Control returns the control record of case id, or nil.
func (ix Runs) Control(id string) *runner.Record { return ix.controls[id] }

// Slip returns the record of a scored line, or nil.
func (ix Runs) Slip(l score.Line) *runner.Record {
	if l.Slip == nil {
		return nil
	}
	return ix.slips[l.Case+"\x00"+l.Slip.ID]
}

// Worst returns worst.md: per tool, the worst refused messages; then every accepted slip, with the
// diff of its stdout against the control's.
func Worst(sc Scorecard, lines []score.Line, ix Runs) string {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	p("# slipcatch: the worst messages\n\n")
	p("Lab slipcatch %s on %s/%s. For each tool, up to %d refused slips whose messages help an agent least:\n", sc.Lab, sc.OS, sc.Arch, WorstPerTool)
	p("J1 fails first (rule %s, %s), then not named or placed near the slip in the head, then the most bytes\n", sc.J1Rule, sc.J1Note)
	p("before the message. The head is the first %d bytes an agent sees.\n", runner.HeadBytes)
	for _, t := range sc.Tools {
		var refused []score.Line
		for _, l := range lines {
			if l.Tool == t.Tool && l.S1.Outcome == score.Pass && l.Slip != nil {
				refused = append(refused, l)
			}
		}
		sort.SliceStable(refused, func(i, j int) bool { return score.Worse(refused[i], refused[j]) })
		p("\n## %s\n", t.Tool)
		if len(refused) == 0 {
			p("\nNo refused slips.\n")
		}
		for i, l := range refused {
			if i == WorstPerTool {
				break
			}
			p("\n### %s %s\n\n", l.Case, l.Slip.ID)
			p("Slip: %s, %q to %q. Command: `%s`. Exit %s (control %s).\n", l.Slip.Kind, l.Slip.Original, l.Slip.Slipped,
				strings.ReplaceAll(ShellLine(l.Argv), "`", "'"), intp(l.S1.Exit), intp(l.S1.ControlExit))
			p("J1 %s", l.J1.Outcome)
			if l.J1.Why != "" {
				p(": %s", l.J1.Why)
			}
			p(". Named or placed near the slip in the head: %s", yesNo(l.PlacedInHead))
			if l.PlacedFar && l.S4.LineDistance != nil {
				p(" (placed far: line %d, %+d from the slip)", l.S4.Line, *l.S4.LineDistance)
			}
			p(". Before the message: %s bytes of %d.\n\n", intp(l.S8.NoiseBytes), l.S8.TotalBytes)
			b.WriteString(codeBlock(l.Head))
		}
	}
	p("\n## Accepted slips\n\n")
	p("These slips ran and exited as the control did, and did not both write an error to stderr and\n")
	p("change stdout: the tool took the slipped input. They are findings. Each shows its stdout against\n")
	p("the control's (- control, + slip).\n")
	n := 0
	for _, l := range lines {
		if l.S1.Outcome != score.Fail || l.Slip == nil {
			continue
		}
		n++
		p("\n### %s %s\n\n", l.Case, l.Slip.ID)
		p("Slip: %s, %q to %q. Command: `%s`. Exit %s, as the control's.", l.Slip.Kind, l.Slip.Original, l.Slip.Slipped,
			strings.ReplaceAll(ShellLine(l.Argv), "`", "'"), intp(l.S1.Exit))
		if l.S1.StdoutMatchesControl != nil && *l.S1.StdoutMatchesControl {
			p(" Stdout equals the control's.\n")
			continue
		}
		p("\n\n")
		rec, ctl := ix.Slip(l), ix.Control(l.Case)
		if rec == nil || ctl == nil || rec.Separate == nil || ctl.Separate == nil {
			p("The stored run has no captures to compare.\n")
			continue
		}
		b.WriteString(codeBlock(Diff(string(ctl.Separate.Stdout), string(rec.Separate.Stdout))))
	}
	if n == 0 {
		p("\nNone.\n")
	}
	return b.String()
}

func intp(p *int) string {
	if p == nil {
		return "?"
	}
	return fmt.Sprint(*p)
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}

// MaxDiffLines is the most lines of each side Diff compares; the rest is summarised.
const MaxDiffLines = 400

// Diff returns a line diff of a (the control) and b (the slip): "  " for common lines, "- " for
// lines only in a, "+ " for lines only in b.
func Diff(a, b string) string {
	al, bl := diffLines(a), diffLines(b)
	var tail string
	if len(al) > MaxDiffLines || len(bl) > MaxDiffLines {
		tail = fmt.Sprintf("... (%d and %d lines; only the first %d of each are compared)\n", len(al), len(bl), MaxDiffLines)
		al, bl = al[:min(len(al), MaxDiffLines)], bl[:min(len(bl), MaxDiffLines)]
	}
	n, m := len(al), len(bl)
	lcs := make([][]int, n+1)
	for i := range lcs {
		lcs[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if al[i] == bl[j] {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	var out strings.Builder
	i, j := 0, 0
	for i < n || j < m {
		switch {
		case i < n && j < m && al[i] == bl[j]:
			out.WriteString("  " + al[i] + "\n")
			i++
			j++
		case i < n && (j == m || lcs[i+1][j] >= lcs[i][j+1]):
			out.WriteString("- " + al[i] + "\n")
			i++
		default:
			out.WriteString("+ " + bl[j] + "\n")
			j++
		}
	}
	if n == 0 && m == 0 {
		out.WriteString("(both empty)\n")
	}
	return out.String() + tail
}

func diffLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}
