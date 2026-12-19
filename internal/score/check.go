package score

import (
	"fmt"

	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// checker checks records one by one, in the order runs.jsonl holds them, so that a crafted or
// mismatched file is an error that names its line and never a panic (SPEC A15).
type checker struct {
	origLen map[string]int // per case with a control: the slip-file's length, or -1
}

func newChecker() *checker { return &checker{origLen: map[string]int{}} }

// add checks rec and returns what is wrong with it, or nil.
func (k *checker) add(rec *runner.Record) error {
	switch rec.Status {
	case runner.StatusRan:
		if rec.Separate == nil || rec.Agent == nil {
			return fmt.Errorf("a record that ran has no separate or agent capture")
		}
	case runner.StatusCouldNotTell:
	default:
		return fmt.Errorf("unknown status %q", rec.Status)
	}
	if rec.Case == "" {
		return fmt.Errorf("the record names no case")
	}
	switch rec.Role {
	case runner.RoleControl:
		if _, dup := k.origLen[rec.Case]; dup {
			return fmt.Errorf("case %s has a second control", rec.Case)
		}
		k.origLen[rec.Case] = -1
		if st := restore(rec); st.orig != nil {
			k.origLen[rec.Case] = len(st.orig)
		}
		return nil
	case runner.RoleSlip:
	default:
		return fmt.Errorf("unknown role %q", rec.Role)
	}
	s := rec.Slip
	n, ok := k.origLen[rec.Case]
	switch {
	case !ok:
		return fmt.Errorf("a slip of case %s comes before the case's control", rec.Case)
	case s == nil:
		return fmt.Errorf("a slip record has no slip")
	case s.Case != "" && s.Case != rec.Case:
		return fmt.Errorf("the slip belongs to case %s, not %s", s.Case, rec.Case)
	case s.Place.Arg < 0 || s.Place.Arg > len(rec.Argv)+1:
		return fmt.Errorf("slip %s has place arg %d, outside its argv", s.ID, s.Place.Arg)
	case s.Place.Letter != nil && (*s.Place.Letter < 0 || *s.Place.Letter > len(s.Original)):
		return fmt.Errorf("slip %s has a letter place outside its token", s.ID)
	case s.Place.Offset != nil && *s.Place.Offset < 0:
		return fmt.Errorf("slip %s has a negative offset", s.ID)
	case s.Place.Line < 0 || s.Place.Col < 0 || s.Place.ColChar < 0:
		return fmt.Errorf("slip %s has a negative line or column", s.ID)
	case s.Family == slip.FamilyFile && s.Edit == nil:
		return fmt.Errorf("file slip %s has no edit", s.ID)
	case s.Edit != nil && (s.Edit.Offset < 0 || s.Edit.Len < 0 || s.Edit.Offset > 1<<40 || s.Edit.Len > 1<<40):
		return fmt.Errorf("slip %s has a negative edit", s.ID)
	case s.Edit != nil && n >= 0 && s.Edit.Offset+s.Edit.Len > n:
		return fmt.Errorf("slip %s edits bytes %d to %d of a %d-byte slip-file", s.ID, s.Edit.Offset, s.Edit.Offset+s.Edit.Len, n)
	}
	return nil
}

// checkRecords checks records built in memory, as ReadRuns checks a file.
func checkRecords(recs []runner.Record) error {
	k := newChecker()
	for i := range recs {
		if err := k.add(&recs[i]); err != nil {
			return fmt.Errorf("runs record %d: %v", i+1, err)
		}
	}
	return nil
}
