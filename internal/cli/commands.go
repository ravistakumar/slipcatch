package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/score"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

func (e *Env) goos() string {
	if e.GOOS != "" {
		return e.GOOS
	}
	return runtime.GOOS
}

func (e *Env) goarch() string {
	if e.GOARCH != "" {
		return e.GOARCH
	}
	return runtime.GOARCH
}

// load reads the case files named by paths. When done is set the command returns code: the paths
// were wrong (2) or a file could not be read (3).
func (e *Env) load(name string, paths []string) (all []*cases.Case, problems []cases.Problem, code int, done bool) {
	if len(paths) == 0 {
		return nil, nil, e.usageError(name, "name the case files or folders to read, such as cases/"), true
	}
	all, problems, err := cases.Load(paths)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil, e.usageError(name, "name case files or folders that exist; %v", err), true
		}
		fmt.Fprintf(e.Stdout, "slipcatch %s: could not read the cases: %v\n", name, err)
		return nil, nil, exitUnsure, true
	}
	return all, problems, 0, false
}

// refuseProblems prints the problems and a last line, and returns exitUnsure.
func (e *Env) refuseProblems(name string, all []*cases.Case, problems []cases.Problem) int {
	for _, p := range problems {
		fmt.Fprintln(e.Stdout, p.Error())
	}
	fmt.Fprintf(e.Stdout, "slipcatch: %s in %s; fix them (slipcatch lint shows them) before %s\n",
		count(len(problems), "problem"), count(len(all), "case"), name)
	return exitUnsure
}

func lint(e *Env, args []string) int {
	fs := flags("lint")
	pos, code, done := e.parseOrRefuse("lint", "lint CASES...", fs, args)
	if done {
		return code
	}
	all, problems, code, done := e.load("lint", pos)
	if done {
		return code
	}
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintln(e.Stdout, p.Error())
		}
		fmt.Fprintf(e.Stdout, "slipcatch: %s in %s; each line says what to write instead\n", count(len(problems), "problem"), count(len(all), "case"))
		return exitUnsure
	}
	files := map[string]bool{}
	for _, c := range all {
		files[c.File] = true
	}
	fmt.Fprintf(e.Stdout, "slipcatch: %s in %s, no problems\n", count(len(all), "case"), count(len(files), "file"))
	return exitOK
}

// plan returns the sampled slips of c.
func plan(c *cases.Case, max int, seed uint64) ([]slip.Slip, error) {
	var file []byte
	if src := c.SlipFileSource(); src != "" {
		b, err := os.ReadFile(src)
		if err != nil {
			return nil, err
		}
		file = b
	}
	return slip.Sample(slip.Enumerate(c, file), seed, max), nil
}

// planAll returns the sampled slips of every case, in case order, and their fingerprint.
func planAll(all []*cases.Case, max int, seed uint64) ([][]slip.Slip, string, error) {
	var flat []slip.Slip
	per := make([][]slip.Slip, len(all))
	for i, c := range all {
		list, err := plan(c, max, seed)
		if err != nil {
			return nil, "", fmt.Errorf("case %s: %v", c.ID, err)
		}
		per[i] = list
		flat = append(flat, list...)
	}
	return per, slip.Fingerprint(flat), nil
}

func slipsCmd(e *Env, args []string) int {
	const usage = "slips CASES... [--max N] [--seed N]"
	fs := flags("slips")
	var s sampling
	s.add(fs, slip.DefaultMax, slip.DefaultSeed)
	pos, code, done := e.parseOrRefuse("slips", usage, fs, args)
	if done {
		return code
	}
	max, seed, msg := s.values()
	if msg != "" {
		return e.usageError("slips", "%s", msg)
	}
	all, problems, code, done := e.load("slips", pos)
	if done {
		return code
	}
	if len(problems) > 0 {
		return e.refuseProblems("listing slips", all, problems)
	}
	per, fp, err := planAll(all, max, seed)
	if err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch: could not read a slip-file: %v\n", err)
		return exitUnsure
	}
	n := 0
	for i, c := range all {
		for _, s := range per[i] {
			fmt.Fprintln(e.Stdout, describe(c, s))
			n++
		}
	}
	fmt.Fprintf(e.Stdout, "slipcatch: %s in %s (seed %d, max %d), fingerprint %s\n", count(n, "slip"), count(len(all), "case"), seed, max, fp)
	return exitOK
}

// describe returns one line for a slip: case, ID, where, and the edit.
func describe(c *cases.Case, s slip.Slip) string {
	where := fmt.Sprintf("argv[%d]", s.Place.Arg)
	if s.Family == slip.FamilyFile {
		where = fmt.Sprintf("%s:%d:%d", s.Place.File, s.Place.Line, s.Place.Col)
	}
	return fmt.Sprintf("%s\t%s\t%s\t%q -> %q", c.ID, s.ID, where, s.Original, s.Slipped)
}

func doctor(e *Env, args []string) int {
	fs := flags("doctor")
	pos, code, done := e.parseOrRefuse("doctor", "doctor [CASES...]", fs, args)
	if done {
		return code
	}
	netns := runner.ProbeNetns()
	fmt.Fprintf(e.Stdout, "slipcatch %s on %s/%s\n", Version, e.goos(), e.goarch())
	if netns.Available {
		fmt.Fprintf(e.Stdout, "network sandbox: yes; %s\n", netns.Why)
	} else {
		fmt.Fprintf(e.Stdout, "network sandbox: no; %s\n", netns.Why)
	}
	sandbox := "network sandbox: no"
	if netns.Available {
		sandbox = "network sandbox: yes"
	}
	if len(pos) == 0 {
		fmt.Fprintf(e.Stdout, "slipcatch: doctor checked this machine, %s\n", sandbox)
		return exitOK
	}
	all, problems, code, done := e.load("doctor", pos)
	if done {
		return code
	}
	if len(problems) > 0 {
		return e.refuseProblems("doctor can check them", all, problems)
	}
	opts := runner.Options{Lab: Version, GOOS: e.goos(), GOARCH: e.goarch(), Netns: netns}
	missing, checked := 0, 0
	for _, c := range all {
		if !c.RunsOn(e.goos()) {
			fmt.Fprintf(e.Stdout, "case %s: skipped, it runs on %s only\n", c.ID, c.OS)
			continue
		}
		checked++
		runVersion := !c.Care
		progs, ver, err := runner.Inspect(e.Ctx, c, opts, runVersion)
		for _, p := range progs {
			fmt.Fprintf(e.Stdout, "case %s: %s at %s (%s)\n", c.ID, p.Name, p.Path, p.SHA256)
		}
		switch {
		case errors.Is(err, runner.ErrNotFound):
			missing++
			fmt.Fprintf(e.Stdout, "case %s: %v; its slips would be could-not-tell [%s]\n", c.ID, err, runner.ReasonNotFound)
		case err != nil:
			missing++
			fmt.Fprintf(e.Stdout, "case %s: could not check: %v [%s]\n", c.ID, err, runner.ReasonSetup)
		case !runVersion:
			fmt.Fprintf(e.Stdout, "case %s: care: yes, version not run; run needs --allow-care\n", c.ID)
		default:
			fmt.Fprintf(e.Stdout, "case %s: version: %s\n", c.ID, firstNonBlankLine(ver))
		}
	}
	if missing > 0 {
		fmt.Fprintf(e.Stdout, "slipcatch: doctor checked %s, %d could not be set up; %s\n", count(checked, "case"), missing, sandbox)
		return exitUnsure
	}
	fmt.Fprintf(e.Stdout, "slipcatch: doctor checked %s, all programs found; %s\n", count(checked, "case"), sandbox)
	return exitOK
}

func runCmd(e *Env, args []string) int {
	const usage = "run CASES... --out DIR [--max N] [--seed N] [--allow-care]"
	fs := flags("run")
	var s sampling
	s.add(fs, slip.DefaultMax, slip.DefaultSeed)
	out := fs.String("out", "", "folder for runs.jsonl")
	allowCare := fs.Bool("allow-care", false, "run cases marked care: yes")
	pos, code, done := e.parseOrRefuse("run", usage, fs, args)
	if done {
		return code
	}
	max, seed, msg := s.values()
	if msg != "" {
		return e.usageError("run", "%s", msg)
	}
	if *out == "" {
		return e.usageError("run", "add --out DIR, a folder for runs.jsonl; usage: slipcatch %s", usage)
	}
	runsPath := filepath.Join(*out, "runs.jsonl")
	if _, err := os.Stat(runsPath); err == nil {
		return e.usageError("run", "choose a new --out folder; %s already holds runs.jsonl", *out)
	}
	all, problems, code, done := e.load("run", pos)
	if done {
		return code
	}
	if len(problems) > 0 {
		return e.refuseProblems("running", all, problems)
	}
	per, fp, err := planAll(all, max, seed)
	if err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch: could not read a slip-file: %v\n", err)
		return exitUnsure
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return e.usageError("run", "give --out a folder that can be made; %v", err)
	}
	f, err := os.OpenFile(runsPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return e.usageError("run", "give --out a folder where runs.jsonl can be written; %v", err)
	}
	w := bufio.NewWriter(f)
	scrub := e.scrubber() // A5: TMPDIR, run roots and HOME are rewritten in everything written
	emit := func(r *runner.Record) error {
		b, err := marshalLine(r)
		if err != nil {
			return err
		}
		_, err = w.Write(scrub.ScrubJSON(b))
		return err
	}

	netns := runner.ProbeNetns()
	if !netns.Available {
		fmt.Fprintf(e.Stdout, "slipcatch: %s\n", netns.Why)
	}
	opts := runner.Options{
		Lab: Version, GOOS: e.goos(), GOARCH: e.goarch(), Date: runner.RunDate(time.Now()),
		Seed: seed, Max: max, Fingerprint: fp,
		AllowCare: *allowCare, Netns: netns,
	}
	var total runner.Summary
	var tools []string
	var runErr error
	for i, c := range all {
		if !c.RunsOn(e.goos()) {
			fmt.Fprintf(e.Stdout, "case %s: skipped, it runs on %s only\n", c.ID, c.OS)
			continue
		}
		if !slices.Contains(tools, c.Tool) {
			tools = append(tools, c.Tool)
		}
		sum, err := runner.RunCase(e.Ctx, c, per[i], opts, emit)
		total.Slips += sum.Slips
		total.Ran += sum.Ran
		total.CouldNotTell += sum.CouldNotTell
		total.Refused += sum.Refused
		if sum.Reason != "" {
			fmt.Fprintf(e.Stdout, "case %s: %s could not tell: %s [%s]\n", c.ID, count(sum.Slips, "slip"), sum.Detail, sum.Reason)
		} else {
			fmt.Fprintf(e.Stdout, "case %s: control passed; %d of %s ran, %d refused\n", c.ID, sum.Ran, count(sum.Slips, "slip"), sum.Refused)
		}
		if err != nil {
			runErr = err
			break
		}
	}
	if err := w.Flush(); err != nil && runErr == nil {
		runErr = err
	}
	if err := f.Close(); err != nil && runErr == nil {
		runErr = err
	}
	if runErr != nil {
		fmt.Fprintf(e.Stdout, "slipcatch: the run stopped: %v; %s is incomplete\n", runErr, runsPath)
		return exitUnsure
	}
	if len(tools) == 0 {
		// Every case is for another system: nothing ran, so the run tells nothing (SPEC A21).
		fmt.Fprintf(e.Stdout, "slipcatch: could not tell: every case runs on another system (os:), so nothing ran on %s\n", e.goos())
		return exitUnsure
	}
	// Score what ran, rerunning S5's fixes with every guard; the last line's counts are the scores'.
	lines, err := e.scoreDir(*out, all, *allowCare)
	if err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch: the runs are in %s, but scoring them failed: %v\n", runsPath, err)
		return exitUnsure
	}
	t := score.Count(lines)
	fmt.Fprintln(e.Stdout, totalsLine(t))
	if t.CouldNotTell > 0 || total.CouldNotTell > 0 {
		return exitUnsure
	}
	return exitOK
}

// firstNonBlankLine is firstLine for version output, which can start with an empty line.
func firstNonBlankLine(b []byte) string {
	for _, line := range strings.Split(string(b), "\n") {
		if t := strings.TrimSpace(line); t != "" {
			return t
		}
	}
	return ""
}

func firstLine(b []byte) string {
	line, _, _ := strings.Cut(string(b), "\n")
	return strings.TrimSpace(line)
}

// count returns "1 slip" or "N slips".
func count(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}
