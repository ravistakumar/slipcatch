// Package slip plants small slips in a case (SPEC section 4): argument slips on argv and file slips
// in the bytes of the case's slip-file. Slips are enumerated in a fixed order, sampled with a seed,
// and fingerprinted. No slip ever removes, edits or moves a protected token, and no slip truncates.
package slip

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strconv"

	"github.com/ravistakumar/slipcatch/internal/cases"
)

// DefaultMax is the most slips sampled per case unless --max says otherwise.
const DefaultMax = 20

// DefaultSeed is the sampling seed unless --seed says otherwise.
const DefaultSeed = 1

// Family names.
const (
	FamilyArg  = "arg"
	FamilyFile = "file"
)

// A Slip is one edit to a case.
type Slip struct {
	Case   string `json:"case"`
	ID     string `json:"id"` // kind@place, unique within the case
	Kind   string `json:"kind"`
	Family string `json:"family"`

	// Original and Slipped are the text before and after the edit: for typos the token, for a
	// dropped value or operand the token and "", for a swap the two tokens joined by one space,
	// and for file slips the bytes edited.
	Original string `json:"original"`
	Slipped  string `json:"slipped"`

	Argv  []string `json:"argv"` // the argv to run: slipped for argument slips, the case's for file slips
	Place Place    `json:"place"`
	Edit  *Edit    `json:"edit,omitempty"` // file slips only

	order int // position in the enumeration, for sorting after sampling
}

// A Place says where a slip is. Argument slips set Arg (the argv index) and, for typos, Letter
// (0-based byte offset inside the token of the first swapped letter). File slips set File, Line,
// Col (bytes), ColChar (characters) and Offset (0-based bytes); lines and columns start at 1.
type Place struct {
	Arg     int    `json:"arg,omitempty"`
	Letter  *int   `json:"letter,omitempty"`
	File    string `json:"file,omitempty"`
	Line    int    `json:"line,omitempty"`
	Col     int    `json:"col,omitempty"`
	ColChar int    `json:"col_char,omitempty"`
	Offset  *int   `json:"offset,omitempty"`
}

// An Edit replaces Len bytes at Offset with With.
type Edit struct {
	Offset int    `json:"offset"`
	Len    int    `json:"len"`
	With   string `json:"with"`
}

// Apply returns data with the slip's file edit made, or data itself for argument slips.
func (s Slip) Apply(data []byte) []byte {
	if s.Edit == nil {
		return data
	}
	out := make([]byte, 0, len(data)-s.Edit.Len+len(s.Edit.With))
	out = append(out, data[:s.Edit.Offset]...)
	out = append(out, s.Edit.With...)
	return append(out, data[s.Edit.Offset+s.Edit.Len:]...)
}

// Enumerate returns every slip of c that its slips key allows, in the fixed order: argument kinds
// then file kinds, each in the order of cases.AllKinds, and inside a kind by argv index and letter,
// or by byte offset. file is the content of slip-file (nil when the case has none). A slip whose
// result equals the original is left out.
func Enumerate(c *cases.Case, file []byte) []Slip {
	var out []Slip
	add := func(s Slip) {
		s.Case = c.ID
		s.order = len(out)
		out = append(out, s)
	}
	for _, k := range cases.ArgKinds {
		if c.Allows(k) {
			for _, s := range argSlips(c, k) {
				add(s)
			}
		}
	}
	if c.SlipFile != "" && file != nil {
		for _, k := range cases.FileKinds {
			if c.Allows(k) {
				for _, s := range fileSlips(c, k, file) {
					add(s)
				}
			}
		}
	}
	return out
}

// Sample returns at most max slips of list (all when max is 0 or more than the list holds). Each
// slip's rank is the SHA-256 of the seed, its case and its ID, so the choice for one case does not
// depend on any other case, on the Go version, or on the order of the list. The result keeps the
// enumeration order.
func Sample(list []Slip, seed uint64, max int) []Slip {
	if max <= 0 || len(list) <= max {
		return slices.Clone(list)
	}
	type ranked struct {
		key string
		s   Slip
	}
	r := make([]ranked, len(list))
	for i, s := range list {
		h := sha256.Sum256([]byte(strconv.FormatUint(seed, 10) + "\x00" + s.Case + "\x00" + s.ID))
		r[i] = ranked{hex.EncodeToString(h[:]), s}
	}
	sort.Slice(r, func(i, j int) bool { return r[i].key < r[j].key })
	out := make([]Slip, max)
	for i := range out {
		out[i] = r[i].s
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].order < out[j].order })
	return out
}

// Fingerprint returns "sha256:" and the hex SHA-256 of the list: the JSON of each slip, one per
// line, in order.
func Fingerprint(list []Slip) string {
	h := sha256.New()
	for _, s := range list {
		b, err := json.Marshal(s)
		if err != nil {
			panic(err) // a Slip always marshals
		}
		h.Write(b)
		h.Write([]byte{'\n'})
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil))
}

// Verify checks a slip against the promises it must keep, whatever code made it: argv[0] is
// unchanged, every protected token of the original argv is still there unchanged and in its
// place, no token is a cut-down copy of the original one, and argument slips change argv while file
// slips do not. It returns nil when they hold.
func Verify(c *cases.Case, s Slip) error {
	orig := c.Argv
	if len(s.Argv) == 0 || s.Argv[0] != orig[0] {
		return fmt.Errorf("the slip changes the program")
	}
	if s.Family == FamilyFile {
		if !slices.Equal(s.Argv, orig) {
			return fmt.Errorf("a file slip changes argv")
		}
		return nil
	}
	if slices.Equal(s.Argv, orig) {
		return fmt.Errorf("the slip leaves argv as it was")
	}
	// Protected tokens: the same tokens, in the same order, each with the same neighbourhood index
	// relative to the start or, after a removal, one less.
	var before, after []string
	for _, t := range orig {
		if c.Protected(t) {
			before = append(before, t)
		}
	}
	for _, t := range s.Argv {
		if c.Protected(t) {
			after = append(after, t)
		}
	}
	if !slices.Equal(before, after) {
		return fmt.Errorf("the slip removes, edits or adds a protected token")
	}
	for i, t := range orig {
		if !c.Protected(t) {
			continue
		}
		if !(i < len(s.Argv) && s.Argv[i] == t) && !(i > 0 && i-1 < len(s.Argv) && s.Argv[i-1] == t && len(s.Argv) < len(orig)) {
			return fmt.Errorf("the slip moves the protected token %q", t)
		}
	}
	// Dropping the value of a protected option changes what the option does.
	if s.Kind == cases.MissingValue {
		opt := orig[s.Place.Arg]
		if len(s.Argv) < len(orig) {
			opt = orig[s.Place.Arg-1]
		}
		if c.Protected(opt) {
			return fmt.Errorf("the slip drops the value of the protected option %q", opt)
		}
		// In both forms the token after the dropped value sits at Place.Arg+1 in the original.
		if feedsNext(c, orig, s.Place.Arg+1) {
			return fmt.Errorf("the slip lets %q take %q as its value", opt, orig[s.Place.Arg+1])
		}
	}
	// No truncation: a typo keeps the token's length.
	if s.Kind == cases.FlagTypo || s.Kind == cases.SubcommandTypo {
		if len(s.Argv) != len(orig) || len(s.Argv[s.Place.Arg]) != len(orig[s.Place.Arg]) {
			return fmt.Errorf("the typo changes the length of the token")
		}
	}
	return nil
}
