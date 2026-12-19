// Package cases reads and checks slipcatch case files (SPEC section 3): blocks that start with
// "== ID" and hold "key: value" lines, one known-good invocation of a tool each.
package cases

import (
	"path/filepath"
	"slices"
)

// Slip kinds, in the fixed order in which slips are enumerated (SPEC section 4).
const (
	FlagTypo       = "flag-typo"
	SubcommandTypo = "subcommand-typo"
	MissingValue   = "missing-value"
	MissingOperand = "missing-operand"
	Swap           = "swap"

	DropClose     = "drop-close"
	DropOpen      = "drop-open"
	DropSeparator = "drop-separator"
	DropQuote     = "drop-quote"
	SwapTokens    = "swap-tokens"
)

// ArgKinds are the argument slips, on argv; FileKinds are the file slips, on the bytes of slip-file.
var (
	ArgKinds  = []string{FlagTypo, SubcommandTypo, MissingValue, MissingOperand, Swap}
	FileKinds = []string{DropClose, DropOpen, DropSeparator, DropQuote, SwapTokens}
)

// AllKinds returns every slip kind in enumeration order.
func AllKinds() []string { return append(append([]string(nil), ArgKinds...), FileKinds...) }

// A Case is one tool, one known-good invocation, and what its control run must give.
type Case struct {
	ID   string `json:"id"`
	File string `json:"file"` // the .cases file, as it was named when loaded
	Line int    `json:"line"` // the line of the "== ID" header

	Tool          string   `json:"tool"`
	Argv          []string `json:"argv"`
	Files         string   `json:"files,omitempty"`     // fixture folder under cases/files/
	SlipFile      string   `json:"slip_file,omitempty"` // path inside work/ that gets file slips
	Expect        int      `json:"expect"`
	ControlStderr string   `json:"control_stderr"` // "empty" or "any"
	Subcommand    int      `json:"subcommand,omitempty"`
	TakesValue    []string `json:"takes_value,omitempty"`
	Protect       []string `json:"protect,omitempty"`
	Slips         []string `json:"slips,omitempty"` // allowed kinds; nil means all that apply
	MayTry        []string `json:"may_try,omitempty"`
	Needs         []string `json:"needs,omitempty"`
	OS            string   `json:"os"` // "darwin", "linux" or "any"
	Care          bool     `json:"care,omitempty"`
	Version       []string `json:"version"`
	Env           []string `json:"env,omitempty"` // NAME=VALUE lines added to the fixed environment; $ROOT is the run root

	lines map[string]int // the line of each key's first appearance
}

// KeyLine returns the line where key first appears in the case, or the header line.
func (c *Case) KeyLine(key string) int {
	if n, ok := c.lines[key]; ok {
		return n
	}
	return c.Line
}

// Has reports whether the case sets key.
func (c *Case) Has(key string) bool {
	_, ok := c.lines[key]
	return ok
}

// FilesDir returns the fixture folder, cases/files/<files> beside the case file, or "" if the case
// has none.
func (c *Case) FilesDir() string {
	if c.Files == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(c.File), "files", filepath.FromSlash(c.Files))
}

// SlipFileSource returns the fixture copy of slip-file, or "" if the case has none.
func (c *Case) SlipFileSource() string {
	if c.SlipFile == "" || c.Files == "" {
		return ""
	}
	return filepath.Join(c.FilesDir(), filepath.FromSlash(c.SlipFile))
}

// Allows reports whether the case allows slips of kind: every kind when slips is not set.
func (c *Case) Allows(kind string) bool {
	return c.Slips == nil || slices.Contains(c.Slips, kind)
}

// RunsOn reports whether the case runs on the operating system goos.
func (c *Case) RunsOn(goos string) bool { return c.OS == "any" || c.OS == goos }

// Programs returns argv[0] and the needs programs, without repeats, in that order.
func (c *Case) Programs() []string {
	out := []string{}
	for _, p := range append([]string{c.Argv[0]}, c.Needs...) {
		if !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return out
}
