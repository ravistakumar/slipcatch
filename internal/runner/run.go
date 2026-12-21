// Package runner runs a case's control and its slips safely (SPEC sections 5 and 6) and records
// what came back. Every run gets a fresh root, a fixed environment, the case's programs only, CPU,
// file-size and wall limits, capped captures, and on Linux a network namespace when the kernel
// allows one. A slip runs only after its case's control run gave what the case expects.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// WallLimit is the wall-clock limit of one run (SPEC section 6).
const WallLimit = 20 * time.Second

// VersionCap is the most bytes of a version command's output kept in each record.
const VersionCap = 1024

// Netns says whether runs get a network namespace, and why or why not.
type Netns struct {
	Available bool
	Why       string
}

// Options are the settings of one slipcatch run.
type Options struct {
	Lab         string // slipcatch's version
	GOOS        string // defaults to runtime.GOOS
	GOARCH      string // defaults to runtime.GOARCH
	Seed        uint64
	Max         int
	Fingerprint string // of the slips of every case in this run
	AllowCare   bool
	Netns       Netns
	Limit       time.Duration // defaults to WallLimit
	Cap         int           // defaults to CaptureCap
	TempDir     string        // parent of the roots; "" is the system temp folder
	LookPath    func(string) (string, error)

	// Date is the run's date as RunDate gives it, the same for every record of one run. A caller
	// that runs several cases sets it once; when it is empty, RunCase takes it from Now as it starts.
	Date string
	// Now is the clock; it defaults to time.Now. Tests set a fixed one so runs.jsonl stays byte-stable.
	Now func() time.Time
}

// RunDate returns the UTC calendar day of t as YYYY-MM-DD, with no time of day.
func RunDate(t time.Time) string { return t.UTC().Format(time.DateOnly) }

func (o *Options) defaults() {
	if o.GOOS == "" {
		o.GOOS = runtime.GOOS
	}
	if o.GOARCH == "" {
		o.GOARCH = runtime.GOARCH
	}
	if o.Limit == 0 {
		o.Limit = WallLimit
	}
	if o.Cap == 0 {
		o.Cap = CaptureCap
	}
	if o.LookPath == nil {
		o.LookPath = exec.LookPath
	}
	if o.Now == nil {
		o.Now = time.Now
	}
	if o.Date == "" {
		o.Date = RunDate(o.Now())
	}
}

// Summary counts what happened to one case.
type Summary struct {
	Slips        int    // slips of the case, run or not
	Ran          int    // slips that ran
	CouldNotTell int    // slips recorded as could-not-tell
	Refused      int    // slips that ran and exited non-zero without a signal or time-out (S1)
	Reason       string // when the whole case could not tell, the reason code
	Detail       string
}

// RunCase runs the control of c and then each slip, and passes every record to emit in order:
// the control first, then the slips. It returns an error only when emit fails or ctx ends.
func RunCase(ctx context.Context, c *cases.Case, slips []slip.Slip, o Options, emit func(*Record) error) (Summary, error) {
	o.defaults()
	sum := Summary{Slips: len(slips)}
	base := Record{
		Lab: o.Lab, OS: o.GOOS, Arch: o.GOARCH, Date: o.Date, Case: c.ID, CaseFile: filepath.Base(c.File), Tool: c.Tool,
		Seed: o.Seed, Max: o.Max, Fingerprint: o.Fingerprint, Expect: c.Expect, ControlStderr: c.ControlStderr,
	}
	// refuse records the control and every slip as could-not-tell.
	refuse := func(reason, detail string, filled *Record) (Summary, error) {
		sum.Reason, sum.Detail = reason, detail
		tmpl := base
		if filled != nil {
			tmpl = *filled
		}
		ctl := tmpl
		ctl.Role, ctl.Status, ctl.Reason, ctl.Detail, ctl.Argv = RoleControl, StatusCouldNotTell, reason, detail, c.Argv
		if err := emit(&ctl); err != nil {
			return sum, err
		}
		for i := range slips {
			r := tmpl
			r.Role, r.Status, r.Reason, r.Detail = RoleSlip, StatusCouldNotTell, reason, detail
			r.Slip, r.Argv = &slips[i], slips[i].Argv
			if err := emit(&r); err != nil {
				return sum, err
			}
			sum.CouldNotTell++
		}
		return sum, nil
	}

	x, reason, detail := setup(ctx, c, o, &base)
	if reason != "" {
		return refuse(reason, detail, nil)
	}

	var file []byte
	if src := c.SlipFileSource(); src != "" {
		b, err := os.ReadFile(src)
		if err != nil {
			return refuse(ReasonSetup, "slip-file could not be read: "+err.Error(), &base)
		}
		file = b
		base.FileSHA256 = BytesSHA256(b)
	}

	// The version command: recorded with every run.
	vres, vroot, err := x.run(c.Version, nil, true)
	if err != nil {
		return refuse(ReasonSetup, "the version command could not run: "+err.Error(), &base)
	}
	vout := vroot.scrub(vres.out.bytes())
	if len(vout) > VersionCap {
		vout = vout[:VersionCap]
	}
	vexit := vres.exit
	base.VersionOutput, base.VersionExit = Text(vout), &vexit

	// The control (P2): it must give the expected exit status and stderr before any slip runs. It
	// also carries the case as written and its fixture, so that score can rerun a fix later.
	ctl := base
	ctl.Role, ctl.Argv = RoleControl, c.Argv
	ctl.CaseText = cases.Format(c)
	fx, err := readFixture(c.FilesDir())
	if err != nil {
		return refuse(ReasonSetup, "the fixture could not be read: "+err.Error(), &base)
	}
	ctl.Fixture = fx
	if err := x.pair(&ctl, c.Argv, nil); err != nil {
		return refuse(ReasonSetup, "the control could not run: "+err.Error(), &base)
	}
	problem := controlProblem(c, &ctl)
	ok := problem == ""
	ctl.ControlOK, ctl.ControlProblem = &ok, problem
	if err := emit(&ctl); err != nil {
		return sum, err
	}
	if !ok {
		sum.Reason, sum.Detail = ReasonControl, problem
		for i := range slips {
			r := base
			r.Role, r.Status, r.Reason, r.Detail = RoleSlip, StatusCouldNotTell, ReasonControl, "the control did not pass: "+problem
			r.Slip, r.Argv = &slips[i], slips[i].Argv
			if err := emit(&r); err != nil {
				return sum, err
			}
			sum.CouldNotTell++
		}
		return sum, nil
	}

	for i := range slips {
		s := &slips[i]
		r := base
		r.Role, r.Slip, r.Argv = RoleSlip, s, s.Argv
		switch {
		case slip.Verify(c, *s) != nil:
			r.Status, r.Reason, r.Detail = StatusCouldNotTell, ReasonProtect, slip.Verify(c, *s).Error()
		case cases.ArgvRefused(s.Argv, c.Care) != "":
			r.Status, r.Reason, r.Detail = StatusCouldNotTell, ReasonNeverRun, cases.ArgvRefused(s.Argv, c.Care)
		default:
			var slipped []byte
			if s.Family == slip.FamilyFile {
				slipped = s.Apply(file)
			}
			if err := x.pair(&r, s.Argv, slipped); err != nil {
				r.Status, r.Reason, r.Detail = StatusCouldNotTell, ReasonSetup, err.Error()
			}
		}
		if r.Status == StatusCouldNotTell {
			sum.CouldNotTell++
		} else {
			sum.Ran++
			if Refused(&r, ctl.Separate) {
				sum.Refused++
			}
		}
		if err := emit(&r); err != nil {
			return sum, err
		}
		if err := ctx.Err(); err != nil {
			return sum, err
		}
	}
	return sum, nil
}

// Refused reports S1 for a record that ran (SPEC A4, A20), against the control's separate run
// ctl: the run ended on its own, without a signal or a time-out, and either its exit status differs
// from the control's, or the status is the same but the slip wrote to stderr where the control
// wrote nothing there and its stdout differs from the control's. The score package scores S1 the
// same way.
func Refused(r *Record, ctl *Separate) bool {
	if r.Status != StatusRan || r.Separate == nil || ctl == nil || r.Separate.Signal != "" || r.Separate.TimedOut {
		return false
	}
	return RefusedBy(r.Separate, ctl)
}

// RefusedBy is the S1 rule on two separate runs that both ended on their own.
func RefusedBy(s, ctl *Separate) bool {
	if s.Exit != ctl.Exit {
		return true
	}
	return len(s.Stderr) > 0 && len(ctl.Stderr) == 0 && !bytes.Equal(s.Stdout, ctl.Stdout)
}

// setup runs the guards that need nothing run, resolves the case's programs once and checks that
// the child's PATH finds exactly those files. It fills base's environment, tool and sandbox, and
// returns the executor for the case's runs, or a reason code and detail when the case may not run.
func setup(ctx context.Context, c *cases.Case, o Options, base *Record) (*executor, string, string) {
	care := c.Care || cases.NeedsCare(c.Programs())
	if care && !o.AllowCare {
		return nil, ReasonCare, "the case is marked care: yes or runs " + strings.Join(cases.CarePrograms, ", ") + " (network, daemon or account hazards); run it only with --allow-care"
	}
	if care && o.GOOS == "linux" && !o.Netns.Available {
		return nil, ReasonNetns, o.Netns.Why
	}
	for _, argv := range [][]string{c.Argv, c.Version} {
		if why := cases.ArgvRefused(argv, c.Care); why != "" {
			return nil, ReasonNeverRun, why
		}
	}
	// Programs: resolved once on this process's PATH; the child's PATH is their folders first.
	var dirs []string
	var progs []Program
	for _, name := range c.Programs() {
		p, err := Resolve(name, o.LookPath)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return nil, ReasonNotFound, name + " is not on PATH; install it or leave this case out"
			}
			return nil, ReasonSetup, fmt.Sprintf("%s could not be resolved: %v", name, err)
		}
		// The file that runs, after links, is checked too: a link named "erase" to rm is still rm.
		if reason, why := realProblem(c, p); why != "" {
			return nil, reason, why
		}
		progs = append(progs, p)
		dirs = append(dirs, filepath.Dir(p.Path))
	}
	// The shell finds each program by name on the child's PATH, so the tool sees its own name as
	// argv[0]; that search must land on exactly the file resolved above.
	childDirs := childPath(dirs)
	for _, p := range progs {
		if got := lookIn(childDirs, p.Name); got != p.Path {
			return nil, ReasonSetup, fmt.Sprintf("the child's PATH finds %s at %q, not at %q", p.Name, got, p.Path)
		}
	}
	prog := progs[0]
	env := Env("$ROOT", dirs, c.Env...)
	base.Env, base.EnvHash = env, EnvHash(env)
	base.ToolPath, base.ToolSHA256 = prog.Path, prog.SHA256
	base.Sandbox = "none"
	useNetns := o.GOOS == "linux" && o.Netns.Available
	if useNetns {
		base.Sandbox = "netns"
	}
	return &executor{ctx: ctx, o: o, c: c, dirs: dirs, netns: useNetns}, "", ""
}

// realProblem checks every name the program goes by on its way to the file that runs: a link named
// "erase" to rm is still rm, also where rm is itself a link to a file named gnurm, and a link to
// docker still needs care: yes (SPEC A12, A14). A link to a wrapper program such as env is refused
// as env itself is in argv (SPEC A19), for the programs the case starts itself: argv[0] and the
// first item of version. Their first name is the one the case uses, which the argv rules have
// judged as a wrapper already. Another needs program may be env: the tool decides what to do
// with it. It returns the reason code and the detail, or "" twice.
func realProblem(c *cases.Case, p Program) (reason, why string) {
	started := p.Name == c.Argv[0] || len(c.Version) > 0 && p.Name == c.Version[0]
	for i, file := range p.Links {
		name := filepath.Base(file)
		as := cases.NeverRunProgram(name)
		switch {
		case as != "":
			return ReasonNeverRun, fmt.Sprintf("%s is %s, which is %s", p.Path, file, cases.OnNeverRunList(name, as))
		case started && i > 0 && cases.WrapperProgram(name):
			where := "the tool itself in argv[0]"
			if p.Name != c.Argv[0] {
				where = "the program itself in version"
			}
			return ReasonNeverRun, fmt.Sprintf("%s is %s, which runs another program; name %s", p.Path, file, where)
		case !c.Care && cases.CareProgram(name):
			return ReasonCare, fmt.Sprintf("%s is %s, which runs only in cases marked care: yes", p.Path, file)
		}
	}
	return "", ""
}

// controlProblem says why a control record does not give what the case expects, or returns "".
func controlProblem(c *cases.Case, r *Record) string {
	s, a := r.Separate, r.Agent
	switch {
	case r.Status == StatusCouldNotTell:
		return "the control could not tell: " + r.Detail
	case s.TimedOut || a.TimedOut:
		return "the control timed out"
	case s.Signal != "" || a.Signal != "":
		return "the control was killed by a signal"
	case s.Exit != c.Expect:
		return fmt.Sprintf("the control exited %d, not %d", s.Exit, c.Expect)
	case a.Exit != c.Expect:
		return fmt.Sprintf("the control's agent-view run exited %d, not %d", a.Exit, c.Expect)
	case c.ControlStderr == "empty" && s.StderrBytes > 0:
		return "the control wrote to stderr: " + firstLine(s.Stderr)
	case r.Nondeterministic:
		return "the control's two runs gave different byte counts"
	case s.StdoutCut || s.StderrCut || a.Cut:
		return "the control's output passed the capture cap"
	}
	return ""
}

func firstLine(b []byte) string {
	line, _, _ := bytes.Cut(b, []byte("\n"))
	s := strings.TrimSpace(string(line))
	if len(s) > 160 {
		s = s[:160] + "..."
	}
	return s
}

// executor runs one case's argv lists in fresh roots.
type executor struct {
	ctx   context.Context
	o     Options
	c     *cases.Case
	dirs  []string
	netns bool
}

// run executes argv once in a fresh root with the case's fixture and, when slipped is not nil,
// slip-file replaced by slipped. The root is removed before run returns; the returned root is
// only for scrubbing its path out of the captures.
func (x *executor) run(argv []string, slipped []byte, merged bool) (execResult, root, error) {
	r, err := newRoot(x.o.TempDir, x.c.FilesDir())
	if err != nil {
		return execResult{}, root{}, err
	}
	defer r.remove()
	if slipped != nil {
		if err := r.writeInWork(x.c.SlipFile, slipped); err != nil {
			return execResult{}, r, err
		}
	}
	// $ROOT in an argv token is the run's root (a file://$ROOT/... URL); the record keeps $ROOT.
	run := make([]string, len(argv))
	for i, a := range argv {
		run[i] = strings.ReplaceAll(a, "$ROOT", r.dir)
	}
	res, err := execOnce(x.ctx, r, Env(r.dir, x.dirs, x.c.Env...), run, merged, x.o.Limit, x.o.Cap, x.netns)
	// A child that left the process group (setsid) is found by the run's HOME and stopped.
	killLeftovers(r)
	if n := r.size(); n > WorkLimit {
		res.overLimit = fmt.Sprintf("the run's root folder holds %d bytes, over the %d-byte limit", n, WorkLimit)
	}
	return res, r, err
}

// pair runs argv twice, streams separate and then merged, and fills rec's captures, head and
// nondeterminism flag.
func (x *executor) pair(rec *Record, argv []string, slipped []byte) error {
	sres, sroot, err := x.run(argv, slipped, false)
	if err != nil {
		return err
	}
	ares, aroot, err := x.run(argv, slipped, true)
	if err != nil {
		return err
	}
	rec.Status = StatusRan
	if why := sres.overLimit + ares.overLimit; why != "" {
		defer func() { rec.Status, rec.Reason, rec.Detail = StatusCouldNotTell, ReasonLimit, why }()
	}
	stdout, stderr := sroot.scrub(sres.out.bytes()), sroot.scrub(sres.errw.bytes())
	rec.Separate = &Separate{
		Exit: sres.exit, Signal: sres.signal, TimedOut: sres.timedOut,
		Stdout: stdout, Stderr: stderr, StdoutCut: sres.out.cut(), StderrCut: sres.errw.cut(),
		StdoutBytes: sres.out.total, StderrBytes: sres.errw.total, DurationMS: sres.dur.Milliseconds(),
	}
	view := aroot.scrub(ares.out.bytes())
	rec.Agent = &Agent{
		Exit: ares.exit, Signal: ares.signal, TimedOut: ares.timedOut,
		View: view, Cut: ares.out.cut(), Bytes: ares.out.total, DurationMS: ares.dur.Milliseconds(),
	}
	rec.Head = Head(view)
	// Byte counts are compared after the root is replaced, since the two roots differ; when a
	// capture was cut, the raw totals are compared instead.
	if rec.Separate.StdoutCut || rec.Separate.StderrCut || rec.Agent.Cut {
		rec.Nondeterministic = sres.out.total+sres.errw.total != ares.out.total
	} else {
		rec.Nondeterministic = len(stdout)+len(stderr) != len(view)
	}
	return nil
}

// Inspect resolves the programs of c on this process's PATH and, when runVersion is set, runs the
// case's version command once in a fresh root. It is what doctor reports.
func Inspect(ctx context.Context, c *cases.Case, o Options, runVersion bool) ([]Program, Text, error) {
	o.defaults()
	var progs []Program
	var dirs []string
	for _, name := range c.Programs() {
		p, err := Resolve(name, o.LookPath)
		if err != nil {
			return progs, nil, err
		}
		// The file that runs, after links, is checked too: a link named "erase" to rm is still rm.
		if _, why := realProblem(c, p); why != "" {
			return progs, nil, errors.New(why)
		}
		progs = append(progs, p)
		dirs = append(dirs, filepath.Dir(p.Path))
	}
	if !runVersion {
		return progs, nil, nil
	}
	if why := cases.ArgvRefused(c.Version, c.Care); why != "" {
		return progs, nil, errors.New(why)
	}
	x := &executor{ctx: ctx, o: o, c: &cases.Case{Env: c.Env}, dirs: dirs, netns: o.GOOS == "linux" && o.Netns.Available}
	res, r, err := x.run(c.Version, nil, true)
	if err != nil {
		return progs, nil, err
	}
	out := r.scrub(res.out.bytes())
	if len(out) > VersionCap {
		out = out[:VersionCap]
	}
	return progs, Text(out), nil
}
