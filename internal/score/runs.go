package score

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// A Rerunner reruns slips of a case, and the fixes fixesFor builds from each fresh view, with
// every guard of the engine (runner.Rerun without its options is the one slipcatch uses). It
// returns the control's rerun and one result per slip.
type Rerunner func(ctx context.Context, c *cases.Case, toolSHA string, slips []slip.Slip, fixesFor func(i int, view []byte) []runner.Fix) (runner.FixRun, []runner.SlipRerun, error)

// Options are the settings of one scoring.
type Options struct {
	Rules *Rules   // nil: the embedded rules
	Rerun Rerunner // nil: nothing runs
	// Cases are the cases the user named for reruns (SPEC A10). A stored case is rerun only when
	// its case_text is the text of one of them byte for byte; its fixture then comes from that
	// case's folder, never from runs.jsonl. Every other refused slip with a pending fix gets S5 ?.
	Cases []*cases.Case
}

// NotRerun starts S5's reason when a slip's fixes were found but not run.
const NotRerun = "not rerun"

// NoRerunWhy is S5's reason when scoring ran without --rerun.
const NoRerunWhy = NotRerun + ": give score --rerun with the case files to judge the fix"

// ReadRuns reads runs.jsonl and checks each record, so that a crafted or mismatched file is an
// error that names its line.
func ReadRuns(r io.Reader) ([]runner.Record, error) {
	var out []runner.Record
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 256<<20)
	k := newChecker()
	n := 0
	for sc.Scan() {
		n++
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var rec runner.Record
		if err := json.Unmarshal(sc.Bytes(), &rec); err != nil {
			return nil, fmt.Errorf("runs.jsonl line %d: %v", n, err)
		}
		if err := k.add(&rec); err != nil {
			return nil, fmt.Errorf("runs.jsonl line %d: %v", n, err)
		}
		out = append(out, rec)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("runs.jsonl after line %d: %v", n, err)
	}
	return out, nil
}

// ReadLines reads scores.jsonl.
func ReadLines(r io.Reader) ([]Line, error) {
	var out []Line
	sc := bufio.NewScanner(r)
	sc.Buffer(nil, 256<<20)
	n := 0
	for sc.Scan() {
		n++
		if strings.TrimSpace(sc.Text()) == "" {
			continue
		}
		var l Line
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return nil, fmt.Errorf("scores.jsonl line %d: %v [%s]", n, err, CodeResultRead)
		}
		if why := l.problem(); why != "" {
			return nil, fmt.Errorf("scores.jsonl line %d: %s; run slipcatch score on the folder again [%s]", n, why, CodeResultRead)
		}
		out = append(out, l)
	}
	return out, sc.Err()
}

// CodeResultRead marks a results file that cannot be read as slipcatch wrote it (SPEC A21).
const CodeResultRead = "E-RESULT-READ"

// toolNameRe is a tool name safe in a file name and a table: what lint allows for argv[0].
var toolNameRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,63}$`)

// problem reports what a scores.jsonl line lacks, or "": a safe tool name, a case, a slip, the
// fingerprint and an outcome for every score.
func (l *Line) problem() string {
	switch {
	case !toolNameRe.MatchString(l.Tool):
		return fmt.Sprintf("the tool %q is not a tool name", l.Tool)
	case l.Case == "":
		return "the case is missing"
	case l.Slip == nil || l.Slip.ID == "":
		return "the slip is missing"
	case l.Fingerprint == "":
		return "the fingerprint is missing"
	}
	for _, o := range []struct{ name, outcome string }{
		{"s1", l.S1.Outcome}, {"s2", l.S2.Outcome}, {"s3", l.S3.Outcome}, {"s4", l.S4.Outcome},
		{"s5", l.S5.Outcome}, {"s6", l.S6.Outcome}, {"s7", l.S7.Outcome}, {"s8", l.S8.Outcome}, {"j1", l.J1.Outcome},
	} {
		switch o.outcome {
		case Pass, Fail, NA, Unsure:
		default:
			return fmt.Sprintf("%s has the outcome %q; it must be pass, fail, n-a or ?", o.name, o.outcome)
		}
	}
	return ""
}

// stored is one case as its control record carries it.
type stored struct {
	ctl    *runner.Record
	c      *cases.Case // parsed from case_text, or nil: only read, never run
	orig   []byte      // the slip-file before any slip, checked against file_sha256, or nil
	run    *cases.Case // the named case file's case to rerun, or nil
	notRun string      // why the case is not rerun, when run is nil
}

// Score computes one Line per slip record of recs, in their order. Records come as runs.jsonl
// holds them: each case's control, then its slips. Fixes are rerun only with o.Rerun set and only
// for cases o.Cases holds byte for byte; otherwise nothing runs.
func Score(ctx context.Context, recs []runner.Record, o Options) ([]Line, error) {
	r := o.Rules
	if r == nil {
		var err error
		if r, err = LoadRules(); err != nil {
			return nil, err
		}
	}
	if err := checkRecords(recs); err != nil {
		return nil, err
	}
	cs := map[string]*stored{}
	var order []string
	for i := range recs {
		rec := &recs[i]
		if rec.Role != runner.RoleControl {
			continue
		}
		if _, dup := cs[rec.Case]; dup {
			continue
		}
		st := restore(rec)
		st.run, st.notRun = match(st, o)
		cs[rec.Case] = st
		order = append(order, rec.Case)
	}
	var lines []Line
	var slipRecs []*runner.Record // the record of each line
	for i := range recs {
		rec := &recs[i]
		if rec.Role != runner.RoleSlip {
			continue
		}
		slipRecs = append(slipRecs, rec)
		in := input{rec: rec, r: r}
		if st := cs[rec.Case]; st != nil {
			in.ctl, in.orig = st.ctl, st.orig
			if st.c != nil {
				in.mayTry = st.c.MayTry
			}
		}
		lines = append(lines, scoreSlip(in))
	}
	for _, id := range order {
		st := cs[id]
		if st.run == nil {
			notRerun(st.ctl.Case, st.notRun, lines)
			continue
		}
		if err := rerunCase(ctx, st, lines, slipRecs, r, o); err != nil {
			return nil, err
		}
	}
	// A slip whose case has no control record: nothing to rerun against.
	for i := range lines {
		if cs[lines[i].Case] == nil {
			notRerun(lines[i].Case, "the run has no control for the case", lines[i:i+1])
		}
	}
	for i := range lines {
		finishS5(&lines[i].S5)
	}
	return lines, nil
}

// notRerun marks the pending fixes of case id in lines as not rerun, for why. A slip whose message
// has no fix keeps S5 fail ("none"); one with a pending fix gets S5 ?.
func notRerun(id, why string, lines []Line) {
	for i := range lines {
		if lines[i].Case != id {
			continue
		}
		pending := false
		for k := range lines[i].S5.Candidates {
			if c := &lines[i].S5.Candidates[k]; c.Run == RunPending {
				c.Run, c.Why, pending = RunNotRun, NotRerun, true
			}
		}
		if pending && lines[i].S5.Outcome == "" {
			lines[i].S5.Outcome, lines[i].S5.Why = Unsure, why
			for _, c := range lines[i].S5.Candidates {
				if c.Run == RunPasses || c.Run == RunFails {
					lines[i].S5.Outcome = "" // finishS5 decides from the runs there are
				}
			}
		}
	}
}

// match finds the named case that the stored case is, byte for byte, and returns it, or nil and
// why the stored case is not rerun.
func match(st *stored, o Options) (*cases.Case, string) {
	if o.Rerun == nil {
		return nil, NoRerunWhy
	}
	var named *cases.Case
	for _, c := range o.Cases {
		if c.ID == st.ctl.Case {
			named = c
			break
		}
	}
	switch {
	case named == nil:
		return nil, NotRerun + ": the case is not in the case files given to --rerun"
	case st.ctl.CaseText == "" || cases.Format(named) != st.ctl.CaseText:
		return nil, NotRerun + ": the case in " + filepath.Base(named.File) + " differs from the case that ran"
	case !slices.Equal(named.Argv, st.ctl.Argv):
		return nil, NotRerun + ": the case's argv differs from the control's"
	}
	if src := named.SlipFileSource(); src != "" {
		b, err := os.ReadFile(src)
		if err != nil {
			return nil, NotRerun + ": the slip-file could not be read: " + err.Error()
		}
		if runner.BytesSHA256(b) != st.ctl.FileSHA256 {
			return nil, NotRerun + ": the slip-file in the case folder differs from the one that ran"
		}
		st.orig = b
	}
	return named, ""
}

// restore reads the case and its slip-file from a control record. They are data only: scoring
// reads them to build fix candidates, and nothing from runs.jsonl ever runs.
func restore(ctl *runner.Record) *stored {
	st := &stored{ctl: ctl}
	if ctl.CaseText == "" {
		return st
	}
	parsed, problems := cases.Parse(ctl.CaseFile, []byte(ctl.CaseText))
	if len(problems) > 0 || len(parsed) != 1 || parsed[0].ID != ctl.Case || !slices.Equal(parsed[0].Argv, ctl.Argv) {
		return st
	}
	c := parsed[0]
	st.c = c
	if c.SlipFile != "" {
		for _, f := range ctl.Fixture {
			if f.Path == c.SlipFile && runner.BytesSHA256(f.Data) == ctl.FileSHA256 {
				st.orig = []byte(f.Data)
			}
		}
	}
	return st
}

// rerunCase reruns the refused slips of one case that have a pending fix, and then their fixes
// (SPEC A17). Each slip is regenerated from the named case file; a stored slip that differs is not
// rerun. The fixes come only from the slip's fresh run, and only when the fresh message is the
// stored one; nothing from runs.jsonl ever runs.
func rerunCase(ctx context.Context, st *stored, lines []Line, recs []*runner.Record, r *Rules, o Options) error {
	c := st.run
	fresh := map[string]slip.Slip{}
	for _, s := range slip.Enumerate(c, st.orig) {
		fresh[s.ID] = s
	}
	var idx []int
	var slips []slip.Slip
	for i := range lines {
		l := &lines[i]
		if l.Case != c.ID || l.S1.Outcome != Pass || !hasPending(l.S5) {
			continue
		}
		s, ok := fresh[l.Slip.ID]
		if !ok || !sameSlip(s, *l.Slip) {
			l.S5 = S5{Outcome: Unsure, Why: NotRerun + ": the slip differs from the case files", Rule: l.S5.Rule}
			continue
		}
		idx = append(idx, i)
		slips = append(slips, s)
	}
	if len(slips) == 0 {
		return nil
	}
	set := func(i int, why string) {
		lines[i].S5 = S5{Outcome: Unsure, Why: why, Rule: lines[i].S5.Rule}
	}
	if st.ctl.Separate == nil {
		for _, i := range idx {
			set(i, "could not tell: the stored control did not run")
		}
		return nil
	}
	views := make([][]byte, len(slips))
	fixesFor := func(k int, view []byte) []runner.Fix {
		views[k] = view
		l := &lines[idx[k]]
		if !bytes.Equal(view, []byte(recs[idx[k]].Agent.View)) {
			return nil
		}
		// The candidates are built again from the fresh view, never from the stored one.
		s := slips[k]
		var slipped []byte
		if s.Family == slip.FamilyFile && st.orig != nil {
			slipped = s.Apply(st.orig)
		}
		text, head := string(runner.StripANSI(view)), string(runner.Head(view))
		s4 := scoreS4(FindPlaces(text, r.Places, slipped), &s, slipped, len(head), r)
		l.S5 = candidates(text, head, &s, c.Argv, st.orig, slipped, s4, c.MayTry, r)
		var fixes []runner.Fix
		for _, cand := range l.S5.Candidates {
			if cand.Run == RunPending && cand.fix != nil {
				fixes = append(fixes, *cand.fix)
			}
		}
		return fixes
	}
	ctlRun, runs, err := o.Rerun(ctx, c, st.ctl.ToolSHA256, slips, fixesFor)
	if err != nil {
		return err
	}
	if len(runs) != len(slips) {
		for _, i := range idx {
			set(i, "could not tell: the rerun did not give one result per slip")
		}
		return nil
	}
	// The fresh control must give what the stored control gave, or the reruns compare apples with
	// pears.
	ctlDiffers := ctlRun.Status == runner.StatusRan && (ctlRun.Exit != st.ctl.Separate.Exit || string(ctlRun.Stdout) != string(st.ctl.Separate.Stdout))
	for k, i := range idx {
		run := runs[k]
		switch {
		case ctlRun.Status != runner.StatusRan:
			set(i, "could not tell: the control's rerun could not tell ["+ctlRun.Reason+"]: "+ctlRun.Detail)
			continue
		case ctlDiffers:
			set(i, "could not tell: the control's rerun differs from the stored control")
			continue
		case run.Status != runner.StatusRan:
			set(i, "could not tell: the slip's rerun could not tell ["+run.Reason+"]: "+run.Detail)
			continue
		case !bytes.Equal(views[k], []byte(recs[i].Agent.View)):
			set(i, "could not tell: the slip's rerun gave another message than the stored one")
			continue
		}
		n := 0
		for c := range lines[i].S5.Candidates {
			cand := &lines[i].S5.Candidates[c]
			if cand.Run != RunPending || cand.fix == nil {
				continue
			}
			if n < len(run.Fixes) {
				judge(cand, run.Fixes[n], ctlRun)
			} else {
				cand.Run, cand.Why = RunUnsure, "the rerun gave no result for this fix"
			}
			n++
		}
	}
	return nil
}

// hasPending reports whether S5 holds a candidate that waits for a rerun.
func hasPending(s5 S5) bool {
	for _, c := range s5.Candidates {
		if c.Run == RunPending {
			return true
		}
	}
	return false
}

// sameSlip reports whether two slips are the same, field for field (the order of enumeration
// aside).
func sameSlip(a, b slip.Slip) bool {
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	return bytes.Equal(ja, jb)
}

// Totals are the counts on the last line of run and score.
type Totals struct {
	Slips        int
	Tools        int
	Refused      int // S1 pass
	PlacedInHead int
	FixesPass    int // S5 pass
	NotRerun     int // refused slips whose fixes were found but not run
	CouldNotTell int // S1 ?
}

// Count returns the totals of lines.
func Count(lines []Line) Totals {
	var t Totals
	var tools []string
	for _, l := range lines {
		t.Slips++
		if !slices.Contains(tools, l.Tool) {
			tools = append(tools, l.Tool)
		}
		if l.S1.Outcome == Pass {
			t.Refused++
		}
		if l.S1.Outcome == Unsure {
			t.CouldNotTell++
		}
		if l.PlacedInHead {
			t.PlacedInHead++
		}
		if l.S5.Outcome == Pass {
			t.FixesPass++
		}
		if l.S5.Outcome == Unsure && strings.HasPrefix(l.S5.Why, NotRerun) {
			t.NotRerun++
		}
	}
	t.Tools = len(tools)
	return t
}
