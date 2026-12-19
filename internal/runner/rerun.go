package runner

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// A Fix is one candidate fix that score reruns (S5): the argv to run and, for a fix to the
// slip-file, the file's whole new content.
type Fix struct {
	Argv []string
	File []byte // nil: the slip-file as the fixture has it
}

// FixRun is what the rerun of one fix, or of the control, gave.
type FixRun struct {
	Status   string // StatusRan or StatusCouldNotTell
	Reason   string // when it could not tell
	Detail   string
	Exit     int
	Signal   string
	TimedOut bool
	Stdout   []byte // the root replaced by $ROOT
}

// SlipRerun is what the rerun of one slip gave: the slip's own run again (merged streams), and
// the runs of the fixes built from that fresh view.
type SlipRerun struct {
	Status string // StatusRan or StatusCouldNotTell
	Reason string
	Detail string
	View   []byte   // the fresh merged output, the root replaced by $ROOT
	Fixes  []FixRun // one per fix fixesFor returned
}

// Rerun reruns slips of case c and then the fixes their fresh messages suggest, through every
// guard RunCase has: the care gate, the namespaces on Linux, the never-run list, the programs
// resolved once and found by the child's PATH, the fixed environment, limits and a fresh root per
// run. It also requires the tool's binary to be the one the run recorded (toolSHA) and the control
// to pass again first; otherwise every slip could not tell.
//
// Nothing stored in a results folder runs (SPEC A17): the slips come from the case files, the
// slip-file from the case's folder, and fixesFor builds the fixes from the view this rerun just
// captured. Each fix must pass CheckFix. Rerun returns the control's rerun and one SlipRerun per
// slip, in order; err is set only when ctx ends.
func Rerun(ctx context.Context, c *cases.Case, toolSHA string, slips []slip.Slip, fixesFor func(i int, view []byte) []Fix, o Options) (FixRun, []SlipRerun, error) {
	o.defaults()
	out := make([]SlipRerun, len(slips))
	refuse := func(reason, detail string) (FixRun, []SlipRerun, error) {
		for i := range out {
			out[i] = SlipRerun{Status: StatusCouldNotTell, Reason: reason, Detail: detail}
		}
		return FixRun{Status: StatusCouldNotTell, Reason: reason, Detail: detail}, out, ctx.Err()
	}
	var base Record
	x, reason, detail := setup(ctx, c, o, &base)
	if reason != "" {
		return refuse(reason, detail)
	}
	if base.ToolSHA256 != toolSHA {
		return refuse(ReasonSetup, fmt.Sprintf("the tool's binary changed since the run (%s now, %s then)", base.ToolSHA256, toolSHA))
	}
	var file []byte
	if src := c.SlipFileSource(); src != "" {
		b, err := os.ReadFile(src)
		if err != nil {
			return refuse(ReasonSetup, "slip-file could not be read: "+err.Error())
		}
		file = b
	}
	var ctl Record
	if err := x.pair(&ctl, c.Argv, nil); err != nil {
		return refuse(ReasonSetup, "the control could not run again: "+err.Error())
	}
	if problem := controlProblem(c, &ctl); problem != "" {
		return refuse(ReasonControl, "the control did not pass again: "+problem)
	}
	ctlRun := FixRun{Status: StatusRan, Exit: ctl.Separate.Exit, Signal: ctl.Separate.Signal, TimedOut: ctl.Separate.TimedOut, Stdout: ctl.Separate.Stdout}
	for i := range slips {
		if err := ctx.Err(); err != nil {
			return ctlRun, out, err
		}
		s := &slips[i]
		if err := slip.Verify(c, *s); err != nil {
			out[i] = SlipRerun{Status: StatusCouldNotTell, Reason: ReasonProtect, Detail: err.Error()}
			continue
		}
		if why := cases.ArgvRefused(s.Argv, c.Care); why != "" {
			out[i] = SlipRerun{Status: StatusCouldNotTell, Reason: ReasonNeverRun, Detail: why}
			continue
		}
		var slipped []byte
		if s.Family == slip.FamilyFile {
			if s.Edit == nil || file == nil || s.Edit.Offset < 0 || s.Edit.Len < 0 || s.Edit.Offset+s.Edit.Len > len(file) {
				out[i] = SlipRerun{Status: StatusCouldNotTell, Reason: ReasonSetup, Detail: "the slip does not fit the slip-file"}
				continue
			}
			slipped = s.Apply(file)
		}
		res, r, err := x.run(s.Argv, slipped, true)
		switch {
		case err != nil:
			out[i] = SlipRerun{Status: StatusCouldNotTell, Reason: ReasonSetup, Detail: err.Error()}
			continue
		case res.overLimit != "":
			out[i] = SlipRerun{Status: StatusCouldNotTell, Reason: ReasonLimit, Detail: res.overLimit}
			continue
		case res.timedOut || res.signal != "":
			out[i] = SlipRerun{Status: StatusCouldNotTell, Reason: ReasonSetup, Detail: "the slip's rerun timed out or was killed"}
			continue
		}
		view := r.scrub(res.out.bytes())
		out[i] = SlipRerun{Status: StatusRan, View: view}
		fixes := fixesFor(i, view)
		out[i].Fixes = make([]FixRun, len(fixes))
		for k, f := range fixes {
			if err := ctx.Err(); err != nil {
				return ctlRun, out, err
			}
			if err := CheckFix(c, f); err != nil {
				out[i].Fixes[k] = FixRun{Status: StatusCouldNotTell, Reason: ReasonProtect, Detail: err.Error()}
				continue
			}
			res, r, err := x.run(f.Argv, f.File, false)
			if err != nil {
				out[i].Fixes[k] = FixRun{Status: StatusCouldNotTell, Reason: ReasonSetup, Detail: err.Error()}
				continue
			}
			out[i].Fixes[k] = FixRun{Status: StatusRan, Exit: res.exit, Signal: res.signal, TimedOut: res.timedOut, Stdout: r.scrub(res.out.bytes())}
		}
	}
	return ctlRun, out, ctx.Err()
}

// CheckFix reports why a fix may not run, or returns nil. A fix to argv keeps the case's length
// and differs from the case's argv in one token at most, never argv[0] and never a protected token;
// it may not hold a never-run token. A fix to the slip-file keeps the case's argv as it is.
func CheckFix(c *cases.Case, f Fix) error {
	if why := cases.ArgvRefused(f.Argv, c.Care); why != "" {
		return fmt.Errorf("the fix: %s", why)
	}
	if len(f.Argv) != len(c.Argv) {
		return fmt.Errorf("the fix has %d argv tokens; the case has %d", len(f.Argv), len(c.Argv))
	}
	if f.File != nil {
		if c.SlipFile == "" {
			return fmt.Errorf("the fix changes a file, but the case has no slip-file")
		}
		if !slices.Equal(f.Argv, c.Argv) {
			return fmt.Errorf("a fix to the slip-file changes argv")
		}
		return nil
	}
	changed := 0
	for i, t := range c.Argv {
		if f.Argv[i] == t {
			continue
		}
		changed++
		switch {
		case i == 0:
			return fmt.Errorf("the fix changes the program")
		case c.Protected(t) || c.Protected(f.Argv[i]):
			return fmt.Errorf("the fix edits the protected token %q", t)
		}
	}
	if changed > 1 {
		return fmt.Errorf("the fix changes %d argv tokens; a fix replaces one", changed)
	}
	return nil
}

// readFixture returns the plain files of the fixture folder dir ("" for none), sorted by path.
func readFixture(dir string) ([]FixtureFile, error) {
	if dir == "" {
		return nil, nil
	}
	var out []FixtureFile
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("the fixture holds %s, which is a link or a special file", p)
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		out = append(out, FixtureFile{Path: filepath.ToSlash(rel), Mode: uint32(info.Mode().Perm()), Data: data})
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}
