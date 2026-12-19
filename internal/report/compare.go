package report

import (
	"fmt"
	"slices"
	"sort"
)

// A Change is one headline share of one tool in two results folders.
type Change struct {
	Tool    string
	Share   string // refused, on_stderr, placed_in_head, fix_passes
	A, B    Share
	Points  float64 // B's percent minus A's, rounded to 0.1
	Dropped bool    // by more than the threshold
	Skipped string  // why it is not compared, or ""
	// UnsureA and UnsureB count the tool's slips that could not tell (S1 ?) in each folder. They
	// are in no share's n, so a different count explains a different n.
	UnsureA, UnsureB int
}

// ShareNames are the headline shares in the order compare prints them.
var ShareNames = []string{"refused", "on_stderr", "placed_in_head", "fix_passes"}

func pick(h Headline, name string) Share {
	switch name {
	case "refused":
		return h.Refused
	case "on_stderr":
		return h.OnStderr
	case "placed_in_head":
		return h.PlacedInHead
	default:
		return h.FixPasses
	}
}

// Compare returns every headline share of every tool in a or b. With failOn >= 0, a share that
// drops by more than failOn points is marked Dropped.
func Compare(a, b Scorecard, failOn float64) []Change {
	byTool := func(sc Scorecard) map[string]Tool {
		m := map[string]Tool{}
		for _, t := range sc.Tools {
			m[t.Tool] = t
		}
		return m
	}
	ta, tb := byTool(a), byTool(b)
	var names []string
	for n := range ta {
		names = append(names, n)
	}
	for n := range tb {
		if !slices.Contains(names, n) {
			names = append(names, n)
		}
	}
	sort.Strings(names)
	var out []Change
	for _, n := range names {
		x, inA := ta[n]
		y, inB := tb[n]
		for _, s := range ShareNames {
			c := Change{Tool: n, Share: s, UnsureA: x.CouldNotTell, UnsureB: y.CouldNotTell}
			switch {
			case !inA:
				c.Skipped, c.B = "only in B", pick(y.Headline, s)
			case !inB:
				c.Skipped, c.A = "only in A", pick(x.Headline, s)
			default:
				c.A, c.B = pick(x.Headline, s), pick(y.Headline, s)
				if c.A.NoData || c.B.NoData {
					c.Skipped = "no data on one side"
				} else {
					c.Points = round1(c.B.Pct - c.A.Pct)
					c.Dropped = failOn >= 0 && -c.Points > failOn
				}
			}
			out = append(out, c)
		}
	}
	return out
}

// String writes a change as one line.
func (c Change) String() string {
	side := func(s Share) string {
		if s.NoData || s.N == 0 {
			return "no data"
		}
		return fmt.Sprintf("%.1f%% (%d/%d)", s.Pct, s.K, s.N)
	}
	line := fmt.Sprintf("%s %s: %s -> %s", c.Tool, c.Share, side(c.A), side(c.B))
	if c.Skipped != "" {
		return line + ", not compared: " + c.Skipped
	}
	line += fmt.Sprintf(", %+.1f points", c.Points)
	if c.A.N != c.B.N {
		line += fmt.Sprintf(" (n %d -> %d; could not tell %d -> %d)", c.A.N, c.B.N, c.UnsureA, c.UnsureB)
	}
	if c.Dropped {
		line += ", DROPPED past the threshold"
	}
	return line
}
