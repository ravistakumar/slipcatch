// Package cli is the slipcatch command line: it reads the arguments, runs one command and returns
// its exit status. The last line of every command agrees with its exit status (P5).
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime/debug"
	"strconv"
	"strings"
)

// Version is slipcatch's version, without a leading v. A release build sets it with -ldflags "-X"
// (scripts/dist.sh). Any other build takes the version Go stamped: the tag or pseudo-version of a
// go install, or of a build in a git checkout. Without one it is "0.1.0-dev".
var Version string

func init() {
	if Version != "" {
		return
	}
	stamped := ""
	if bi, ok := debug.ReadBuildInfo(); ok {
		stamped = bi.Main.Version
	}
	Version = buildVersion(stamped)
}

// buildVersion returns the version for a build that -ldflags did not name: the version Go stamped
// into it without its v, or "0.1.0-dev" when Go stamped none ("" or "(devel)").
func buildVersion(stamped string) string {
	if v, ok := strings.CutPrefix(stamped, "v"); ok && v != "" {
		return v
	}
	return "0.1.0-dev"
}

// Exit statuses (P5).
const (
	exitOK     = 0 // done
	exitFail   = 1 // a threshold failed (only compare --fail-on)
	exitUsage  = 2 // called wrongly
	exitUnsure = 3 // could not tell: a case or guard problem
)

// Env is everything a command may use from outside the program.
type Env struct {
	Stdout io.Writer
	Stderr io.Writer
	GOOS   string
	GOARCH string
	Ctx    context.Context
}

type command struct {
	name    string
	usage   string
	summary string
	run     func(e *Env, args []string) int
}

var commands []command

func init() {
	commands = []command{
		{"doctor", "doctor [CASES...]", "check this machine: programs, versions, network sandbox", doctor},
		{"lint", "lint CASES...", "check case files; exit 3 on any problem", lint},
		{"slips", "slips CASES... [--max N] [--seed N]", "print every slip and a fingerprint; runs nothing", slipsCmd},
		{"run", "run CASES... --out DIR [--max N] [--seed N] [--allow-care]", "run controls, then slips; write and score DIR/runs.jsonl", runCmd},
		{"score", "score DIR [--rerun CASES...] [--allow-care]", "recompute DIR/scores.jsonl from DIR/runs.jsonl; runs nothing without --rerun", scoreCmd},
		{"report", "report DIR [--out DIR]", "write the scorecard, worst messages and draft rows", reportCmd},
		{"compare", "compare DIR_A DIR_B [--fail-on PCT]", "compare the headline shares of two results folders", compareCmd},
		{"table", "table RESULTS... --out DIR [--check]", "write the table pages from results folders; --check exits 3 if they are stale", tableCmd},
		{"version", "version", "print the version", version},
	}
}

// Main runs one command line (without the program name) and returns its exit status.
func Main(args []string, e Env) int {
	if e.Ctx == nil {
		e.Ctx = context.Background()
	}
	if len(args) == 0 {
		fmt.Fprintf(e.Stderr, "slipcatch: name a command (%s); run slipcatch help for more\n", strings.Join(commandNames(), ", "))
		return exitUsage
	}
	switch args[0] {
	case "help", "-h", "-help", "--help":
		writeHelp(e.Stdout)
		return exitOK
	}
	for _, c := range commands {
		if c.name == args[0] {
			return c.run(&e, args[1:])
		}
	}
	fmt.Fprintf(e.Stderr, "slipcatch: use one of the commands %s; %q is not one\n", strings.Join(commandNames(), ", "), args[0])
	return exitUsage
}

func commandNames() []string {
	names := make([]string, len(commands))
	for i, c := range commands {
		names[i] = c.name
	}
	return names
}

func writeHelp(w io.Writer) {
	fmt.Fprint(w, "slipcatch plants one small slip at a time in a tool's known-good input, runs the tool safely, and records what comes back.\n\nUsage:\n")
	for _, c := range commands {
		fmt.Fprintf(w, "  slipcatch %-62s %s\n", c.usage, c.summary)
	}
	fmt.Fprint(w, "\nExit status: 0 done, 1 a threshold failed (compare --fail-on), 2 called wrongly, 3 could not tell\n(a case or guard problem, a slip that could not tell, or a results folder that holds a private path).\n")
}

func version(e *Env, args []string) int {
	if len(args) > 0 {
		return e.usageError("version", "version takes no arguments; remove %q", args[0])
	}
	fmt.Fprintf(e.Stdout, "slipcatch %s\n", Version)
	return exitOK
}

// usageError prints a usage refusal for command name, remedy first, and returns exitUsage.
func (e *Env) usageError(name, format string, args ...any) int {
	fmt.Fprintf(e.Stderr, "slipcatch %s: %s\n", name, fmt.Sprintf(format, args...))
	return exitUsage
}

// flags returns a flag set for command name that prints nothing itself.
func flags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return fs
}

// parse parses args with fs, allowing flags after positional arguments, and returns the positional
// arguments. "--" ends the flags.
func parse(fs *flag.FlagSet, args []string) ([]string, error) {
	var pos []string
	for {
		if err := fs.Parse(args); err != nil {
			return nil, err
		}
		rest := fs.Args()
		if used := len(args) - len(rest); used > 0 && args[used-1] == "--" {
			return append(pos, rest...), nil
		}
		if len(rest) == 0 {
			return pos, nil
		}
		pos, args = append(pos, rest[0]), rest[1:]
	}
}

// parseOrRefuse parses args for command name; when done is set the command returns code.
func (e *Env) parseOrRefuse(name, usage string, fs *flag.FlagSet, args []string) (pos []string, code int, done bool) {
	pos, err := parse(fs, args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprintf(e.Stdout, "usage: slipcatch %s\n", usage)
		return nil, exitOK, true
	case err != nil:
		return nil, e.usageError(name, "%v; usage: slipcatch %s", err, usage), true
	}
	return pos, 0, false
}

// sampling holds the --max and --seed flags shared by slips and run.
type sampling struct {
	max  string
	seed string
}

func (s *sampling) add(fs *flag.FlagSet, defMax int, defSeed uint64) {
	fs.StringVar(&s.max, "max", strconv.Itoa(defMax), "most slips per case")
	fs.StringVar(&s.seed, "seed", strconv.FormatUint(defSeed, 10), "sampling seed")
}

// values returns the parsed flags or a message for a usage error.
func (s *sampling) values() (max int, seed uint64, msg string) {
	max, err := strconv.Atoi(s.max)
	if err != nil || max < 1 {
		return 0, 0, fmt.Sprintf("give --max a whole number of 1 or more; %q is not one", s.max)
	}
	seed, err = strconv.ParseUint(s.seed, 10, 64)
	if err != nil {
		return 0, 0, fmt.Sprintf("give --seed a whole number from 0 to %d; %q is not one", uint64(1<<64-1), s.seed)
	}
	return max, seed, ""
}
