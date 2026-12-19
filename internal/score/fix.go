package score

import (
	"bytes"
	"path"
	"slices"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// MaxCandidates is the most candidates taken from one message.
const MaxCandidates = 5

// Candidate runs.
const (
	RunPasses  = "passes"
	RunFails   = "fails"
	RunNotRun  = "not run"
	RunUnsure  = "?"
	RunPending = "pending"
)

// candidates extracts the fixes a message proposes with the suggestion grammar and builds each
// fix's input. An argument fix replaces the slipped token (keeping its dashes) or puts back the
// dropped word; it may run only when it restores the original argv or its token is in may-try. A
// file fix inserts or replaces the text at the reported place (a fix-it names its own range). The
// S5 outcome is left pending for finishS5.
func candidates(view, head string, s *slip.Slip, ctlArgv []string, orig, slipped []byte, s4 S4, mayTry []string, r *Rules) S5 {
	out := S5{Rule: r.Suggestions.Version}
	type match struct {
		start, end int
		p          Pattern
		m          []int
	}
	// At one start offset the earlier pattern of the grammar wins ("Did you mean this? list" is
	// did-you-mean-this, never did-you-mean with "this").
	var ms []match
	taken := map[int]bool{}
	for _, p := range r.Suggestions.Patterns {
		for _, m := range p.Re.FindAllStringSubmatchIndex(view, -1) {
			if taken[m[0]] {
				continue
			}
			taken[m[0]] = true
			ms = append(ms, match{m[0], m[1], p, m})
		}
	}
	slices.SortStableFunc(ms, func(a, b match) int { return a.start - b.start })
	seen := map[string]bool{}
	for _, m := range ms {
		x := group(m.p.Re, view, m.m, "x")
		if seen[m.p.ID+"\x00"+x] || len(out.Candidates) >= MaxCandidates {
			continue
		}
		seen[m.p.ID+"\x00"+x] = true
		base := Candidate{Pattern: m.p.ID, Text: x, InHead: m.end <= len(head)}
		switch {
		case s == nil:
		case s.Family == slip.FamilyArg:
			out.Candidates = append(out.Candidates, argCandidate(base, s, ctlArgv, mayTry))
		case m.p.ID == "fix-it":
			c := base
			c.Edit = "replace"
			if f := group(m.p.Re, view, m.m, "file"); path.Base(f) != path.Base(s.Place.File) {
				c.Run, c.Why = RunNotRun, "the fix-it is for another file"
			} else {
				l1, c1 := atoi(group(m.p.Re, view, m.m, "line")), atoi(group(m.p.Re, view, m.m, "col"))
				l2, c2 := atoi(group(m.p.Re, view, m.m, "line2")), atoi(group(m.p.Re, view, m.m, "col2"))
				c.Line, c.Col = l1, c1
				c = fileCandidate(c, ctlArgv, orig, slipped, l1, c1, l2, c2)
			}
			out.Candidates = append(out.Candidates, c)
		default:
			if s4.Line == 0 {
				c := base
				c.Run, c.Why = RunNotRun, "no reported place to write it"
				out.Candidates = append(out.Candidates, c)
				continue
			}
			col := s4.Col
			if col == 0 {
				col = 1
			}
			ins, rep := base, base
			ins.Edit, ins.Line, ins.Col = "insert", s4.Line, col
			rep.Edit, rep.Line, rep.Col = "replace", s4.Line, col
			out.Candidates = append(out.Candidates,
				fileCandidate(ins, ctlArgv, orig, slipped, s4.Line, col, s4.Line, col),
				fileCandidate(rep, ctlArgv, orig, slipped, s4.Line, col, s4.Line, col+1))
		}
	}
	if len(out.Candidates) == 0 {
		out.Outcome, out.Why = Fail, "none"
	}
	return out
}

// argCandidate builds the argv of an argument fix. Only this function builds a fix's argv.
func argCandidate(c Candidate, s *slip.Slip, ctlArgv []string, mayTry []string) Candidate {
	i := s.Place.Arg
	var argv []string
	tok := c.Text
	switch s.Kind {
	case cases.FlagTypo, cases.SubcommandTypo:
		if dashes := len(s.Slipped) - len(strings.TrimLeft(s.Slipped, "-")); dashes > 0 && !strings.HasPrefix(tok, "-") {
			tok = s.Slipped[:dashes] + tok
		}
		if i < 1 || i >= len(s.Argv) {
			break
		}
		argv = slices.Clone(s.Argv)
		argv[i] = tok
	case cases.MissingValue:
		if s.Slipped != "" { // --opt=value written as --opt
			if i < 1 || i >= len(s.Argv) {
				break
			}
			argv = slices.Clone(s.Argv)
			argv[i] = s.Slipped + "=" + tok
			tok = argv[i]
		} else if i >= 1 && i <= len(s.Argv) {
			argv = slices.Insert(slices.Clone(s.Argv), i, tok)
		}
	case cases.MissingOperand:
		if i >= 1 && i <= len(s.Argv) {
			argv = slices.Insert(slices.Clone(s.Argv), i, tok)
		}
	default:
		c.Run, c.Why = RunNotRun, "a swap moves two words; there is no single word to replace"
		return c
	}
	if argv == nil {
		c.Run, c.Why = RunNotRun, "the slip's place is outside argv"
		return c
	}
	c.Argv = argv
	c.Restore = slices.Equal(argv, ctlArgv)
	if !c.Restore && !slices.Contains(mayTry, tok) {
		c.Run, c.Why = RunNotRun, "candidate not run: it is neither the original token nor in the case's may-try"
		return c
	}
	c.Run = RunPending
	c.fix = &runner.Fix{Argv: argv}
	return c
}

// fileCandidate writes c.Text over the bytes from (l1, c1) to (l2, c2) of the slipped file: an
// insertion when the two are equal.
func fileCandidate(c Candidate, ctlArgv []string, orig, slipped []byte, l1, c1, l2, c2 int) Candidate {
	if slipped == nil {
		c.Run, c.Why = RunUnsure, "the stored run has no copy of the input file"
		return c
	}
	a, ok1 := offset(slipped, l1, c1)
	b, ok2 := offset(slipped, l2, c2)
	if !ok1 || !ok2 || b < a {
		c.Run, c.Why = RunNotRun, "the reported place is outside the file"
		return c
	}
	fixed := make([]byte, 0, len(slipped)+len(c.Text))
	fixed = append(fixed, slipped[:a]...)
	fixed = append(fixed, c.Text...)
	fixed = append(fixed, slipped[b:]...)
	c.Restore = bytes.Equal(fixed, orig)
	c.Run = RunPending
	c.fix = &runner.Fix{Argv: slices.Clone(ctlArgv), File: fixed}
	return c
}

// offset returns the byte offset of 1-based line l and byte column col in data. A column one past
// the end of the line is the line's end.
func offset(data []byte, l, col int) (int, bool) {
	if l < 1 || col < 1 {
		return 0, false
	}
	start := 0
	for n := 1; n < l; n++ {
		i := bytes.IndexByte(data[start:], '\n')
		if i < 0 {
			return 0, false
		}
		start += i + 1
	}
	end := len(data)
	if i := bytes.IndexByte(data[start:], '\n'); i >= 0 {
		end = start + i
	}
	off := start + col - 1
	if off > end {
		return 0, false
	}
	return off, true
}

// finishS5 sets the outcome of S5 from its candidates' runs.
func finishS5(s5 *S5) {
	if s5.Outcome != "" {
		return
	}
	passes, fails := false, false
	for _, c := range s5.Candidates {
		switch c.Run {
		case RunPasses:
			passes = true
			if c.Restore {
				s5.Restores = true
			}
		case RunFails:
			fails = true
		}
	}
	switch {
	case passes:
		s5.Outcome, s5.Why = Pass, "candidate passes"
	case fails:
		s5.Outcome, s5.Why = Fail, "candidate fails"
	default:
		s5.Outcome, s5.Why = Unsure, "candidate not run"
		for _, c := range s5.Candidates {
			if c.Run == RunUnsure {
				s5.Why = "could not tell"
			}
		}
	}
}

// judge sets a candidate's run from its rerun: it passes when it ran and gave the control's exit
// status and stdout.
func judge(c *Candidate, run runner.FixRun, ctl runner.FixRun) {
	switch {
	case run.Status != runner.StatusRan:
		c.Run, c.Why = RunUnsure, "the rerun could not tell"
		if run.Reason != "" {
			c.Why += " [" + run.Reason + "]: " + run.Detail
		}
	case run.TimedOut || run.Signal != "":
		c.Run, c.Why = RunUnsure, "the rerun timed out or was killed"
	case run.Exit == ctl.Exit && bytes.Equal(run.Stdout, ctl.Stdout):
		c.Run, c.Why = RunPasses, ""
	default:
		c.Run, c.Why = RunFails, "the rerun's exit status or stdout differs from the control's"
	}
}
