package slip

import (
	"slices"
	"strconv"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/cases"
)

// argSlips returns the argument slips of one kind, in order of argv index, then letter.
func argSlips(c *cases.Case, kind string) []Slip {
	argv := c.Argv
	dd := doubleDash(argv)
	var out []Slip
	switch kind {
	case cases.FlagTypo:
		for i := 1; i < dd; i++ {
			t := argv[i]
			if !strings.HasPrefix(t, "--") || len(t) < 4 || c.Protected(t) || isValue(c, i) {
				continue
			}
			end := len(t)
			if eq := strings.IndexByte(t, '='); eq >= 0 {
				end = eq
			}
			for _, s := range letterSwaps(t, 2, end) {
				s.Kind, s.Place.Arg = kind, i
				out = append(out, withToken(c, s, i))
			}
		}
	case cases.SubcommandTypo:
		i := c.Subcommand
		if i < 1 || i >= len(argv) || c.Protected(argv[i]) {
			break
		}
		for _, s := range letterSwaps(argv[i], 0, len(argv[i])) {
			s.Kind, s.Place.Arg = kind, i
			out = append(out, withToken(c, s, i))
		}
	case cases.MissingValue:
		for i := 1; i < dd; i++ {
			t := argv[i]
			if c.Protected(t) {
				continue
			}
			if slices.Contains(c.TakesValue, t) && i+1 < len(argv) && i+1 != dd && !c.Protected(argv[i+1]) && !feedsNext(c, argv, i+2) {
				out = append(out, Slip{
					Kind: kind, Family: FamilyArg, Original: argv[i+1], Slipped: "",
					Argv: without(argv, i+1), Place: Place{Arg: i + 1},
				})
				continue
			}
			if name, _, ok := strings.Cut(t, "="); ok && strings.HasPrefix(t, "-") && slices.Contains(c.TakesValue, name) && !feedsNext(c, argv, i+1) {
				argv2 := slices.Clone(argv)
				argv2[i] = name
				out = append(out, Slip{
					Kind: kind, Family: FamilyArg, Original: t, Slipped: name,
					Argv: argv2, Place: Place{Arg: i},
				})
			}
		}
	case cases.MissingOperand:
		pos := positionals(c)
		if len(pos) == 0 {
			break
		}
		i := pos[len(pos)-1]
		if c.Protected(argv[i]) {
			break
		}
		out = append(out, Slip{
			Kind: kind, Family: FamilyArg, Original: argv[i], Slipped: "",
			Argv: without(argv, i), Place: Place{Arg: i},
		})
	case cases.Swap:
		for i := 1; i+1 < len(argv); i++ {
			a, b := argv[i], argv[i+1]
			if a == b || c.Protected(a) || c.Protected(b) {
				continue // "--" is protected, so no swap crosses it
			}
			if c.Care && (i == c.Subcommand || i+1 == c.Subcommand) {
				continue // a care tool's subcommand never moves (research 4.2, guard 1)
			}
			argv2 := slices.Clone(argv)
			argv2[i], argv2[i+1] = b, a
			out = append(out, Slip{
				Kind: kind, Family: FamilyArg, Original: a + " " + b, Slipped: b + " " + a,
				Argv: argv2, Place: Place{Arg: i},
			})
		}
	}
	for k := range out {
		out[k].ID = kind + "@" + argPlace(out[k].Place)
	}
	return out
}

// feedsNext reports whether dropping a value would let its option take argv[next] instead, where
// that is not allowed: argv[next] is protected (so "-e TODO --" never becomes "-e --"), or it is the
// last token (the operand the command acts on). Nothing following the option is fine.
func feedsNext(c *cases.Case, argv []string, next int) bool {
	return next < len(argv) && (c.Protected(argv[next]) || next == len(argv)-1)
}

// letterSwaps returns one slip for each pair of adjacent ASCII letters in tok[from:to] whose swap
// changes tok. Each slip's Slipped is the whole new token and Place.Letter the first letter's index.
func letterSwaps(tok string, from, to int) []Slip {
	var out []Slip
	for j := from; j+1 < to; j++ {
		a, b := tok[j], tok[j+1]
		if a == b || !isLetter(a) || !isLetter(b) {
			continue
		}
		nb := []byte(tok)
		nb[j], nb[j+1] = b, a
		letter := j
		out = append(out, Slip{Family: FamilyArg, Original: tok, Slipped: string(nb), Place: Place{Letter: &letter}})
	}
	return out
}

// withToken sets the slip's argv to the case's argv with token i replaced by s.Slipped.
func withToken(c *cases.Case, s Slip, i int) Slip {
	s.Argv = slices.Clone(c.Argv)
	s.Argv[i] = s.Slipped
	return s
}

func argPlace(p Place) string {
	s := strconv.Itoa(p.Arg)
	if p.Letter != nil {
		s += ":" + strconv.Itoa(*p.Letter)
	}
	return s
}

func isLetter(b byte) bool { return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z' }

// doubleDash returns the index of the first "--" in argv, or len(argv).
func doubleDash(argv []string) int {
	if i := slices.Index(argv, "--"); i >= 0 {
		return i
	}
	return len(argv)
}

// isValue reports whether argv[i] is the value of an option the case lists in takes-value.
func isValue(c *cases.Case, i int) bool {
	return i > 1 && slices.Contains(c.TakesValue, c.Argv[i-1])
}

// positionals returns the argv indexes of the operands: words that are not options, not the values
// of takes-value options, and not the subcommand; every word after "--" is an operand.
func positionals(c *cases.Case) []int {
	var out []int
	dd := doubleDash(c.Argv)
	for i := 1; i < len(c.Argv); i++ {
		t := c.Argv[i]
		switch {
		case i == dd:
		case i > dd:
			out = append(out, i)
		case i == c.Subcommand, isValue(c, i):
		case strings.HasPrefix(t, "-") && t != "-":
		default:
			out = append(out, i)
		}
	}
	return out
}

func without(argv []string, i int) []string {
	out := slices.Clone(argv[:i])
	return append(out, argv[i+1:]...)
}
