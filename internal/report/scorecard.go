package report

import (
	"math"
	"slices"
	"sort"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/score"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// Format names the scorecard.json format; it changes only when a field changes meaning.
const Format = "slipcatch scorecard 1"

// Z is the normal quantile of a 95% interval.
const Z = 1.959963984540054

// A Share is k of n with its percent and 95% Wilson interval, in percent, rounded to 0.1. With n
// 0 the percent and interval are 0 and NoData is set.
type Share struct {
	K      int     `json:"k"`
	N      int     `json:"n"`
	Pct    float64 `json:"pct"`
	Lo     float64 `json:"lo"`
	Hi     float64 `json:"hi"`
	NoData bool    `json:"no_data,omitempty"`
}

// Wilson returns the 95% Wilson score interval of k successes in n trials, as fractions.
func Wilson(k, n int) (lo, hi float64) {
	if n == 0 {
		return 0, 0
	}
	p := float64(k) / float64(n)
	nf := float64(n)
	z2 := Z * Z
	den := 1 + z2/nf
	center := (p + z2/(2*nf)) / den
	half := Z * math.Sqrt(p*(1-p)/nf+z2/(4*nf*nf)) / den
	return math.Max(0, center-half), math.Min(1, center+half)
}

// NewShare returns k of n as a Share.
func NewShare(k, n int) Share {
	if n == 0 {
		return Share{NoData: true}
	}
	lo, hi := Wilson(k, n)
	return Share{K: k, N: n, Pct: round1(100 * float64(k) / float64(n)), Lo: round1(100 * lo), Hi: round1(100 * hi)}
}

func round1(x float64) float64 { return math.Round(x*10) / 10 }

// Counts are the outcomes of one score.
type Counts struct {
	Pass   int `json:"pass"`
	Fail   int `json:"fail"`
	NA     int `json:"n-a"`
	Unsure int `json:"?"`
}

func (c *Counts) add(outcome string) {
	switch outcome {
	case score.Pass:
		c.Pass++
	case score.Fail:
		c.Fail++
	case score.NA:
		c.NA++
	default:
		c.Unsure++
	}
}

// share returns pass of pass and fail.
func (c Counts) share() Share { return NewShare(c.Pass, c.Pass+c.Fail) }

// Headline holds the mechanical headline shares (SPEC section 5).
type Headline struct {
	Refused      Share `json:"refused"`        // S1
	OnStderr     Share `json:"on_stderr"`      // S2
	PlacedInHead Share `json:"placed_in_head"` // named (S3, argument slips) or placed near the slip (S4 within 1 line, file slips) in the head
	FixPasses    Share `json:"fix_passes"`     // S5
}

// ScoreCounts are the outcome counts of every score.
type ScoreCounts struct {
	S1 Counts `json:"s1"`
	S2 Counts `json:"s2"`
	S3 Counts `json:"s3"`
	S4 Counts `json:"s4"`
	S5 Counts `json:"s5"`
	S6 Counts `json:"s6"`
	S7 Counts `json:"s7"`
	S8 Counts `json:"s8"`
	J1 Counts `json:"j1"`
}

// Group is the figures of a set of slips: one tool, or one slip kind of a tool.
type Group struct {
	Slips        int         `json:"slips"`
	CouldNotTell int         `json:"could_not_tell"`      // S1 ?
	Accepted     int         `json:"accepted"`            // S1 fail
	PlacedFar    int         `json:"placed_far"`          // file slips whose reported place is more than 1 line away
	NotRerun     int         `json:"not_rerun,omitempty"` // refused slips whose fix was found but not rerun (S5 ?)
	Headline     Headline    `json:"headline"`
	J1           Share       `json:"j1"`
	Scores       ScoreCounts `json:"scores"`

	placedK, placedN int
}

// Kind is the figures of one slip kind of a tool.
type Kind struct {
	Kind string `json:"kind"`
	Group
}

// Tool is the figures of one tool.
type Tool struct {
	Tool     string   `json:"tool"`
	Versions []string `json:"versions"` // first line of each version output seen
	Cases    []string `json:"cases"`
	Group
	Kinds []Kind `json:"kinds"`
}

// Scorecard is scorecard.json.
type Scorecard struct {
	Format      string         `json:"format"`
	Lab         string         `json:"lab"`
	OS          string         `json:"os"`
	Arch        string         `json:"arch"`
	Date        string         `json:"date"` // the run's UTC day, YYYY-MM-DD; "" for runs made before runs.jsonl had it
	Seed        uint64         `json:"seed"`
	Max         int            `json:"max"`
	Fingerprint string         `json:"fingerprint"`
	Rules       score.Versions `json:"rules"`
	J1Rule      string         `json:"j1_rule"`
	J1Note      string         `json:"j1_note"`
	Slips       int            `json:"slips"`
	Tools       []Tool         `json:"tools"`
}

func (g *Group) add(l score.Line) {
	g.Slips++
	s := &g.Scores
	s.S1.add(l.S1.Outcome)
	s.S2.add(l.S2.Outcome)
	s.S3.add(l.S3.Outcome)
	s.S4.add(l.S4.Outcome)
	s.S5.add(l.S5.Outcome)
	s.S6.add(l.S6.Outcome)
	s.S7.add(l.S7.Outcome)
	s.S8.add(l.S8.Outcome)
	s.J1.add(l.J1.Outcome)
	switch l.S1.Outcome {
	case score.Unsure:
		g.CouldNotTell++
	case score.Fail:
		g.Accepted++
	}
	if l.S1.Outcome == score.Pass && placedApplies(l) {
		g.placedN++
		if l.PlacedInHead {
			g.placedK++
		}
	}
	if l.PlacedFar {
		g.PlacedFar++
	}
	if l.S5.Outcome == score.Unsure && strings.HasPrefix(l.S5.Why, score.NotRerun) {
		g.NotRerun++
	}
}

// placedApplies reports whether a refused slip counts in the base of "named or placed near the
// slip in the head": every file slip, and an argument slip that S3 applies to (a dropped operand
// leaves nothing to name).
func placedApplies(l score.Line) bool {
	if l.Slip != nil && l.Slip.Family == slip.FamilyFile {
		return true
	}
	return l.S3.Outcome == score.Pass || l.S3.Outcome == score.Fail
}

// Bases says, for each headline share, which slips its n counts. Both sides of a comparison use
// these same rules; a slip that could not tell (S1 ?) is never in any base.
var Bases = map[string]string{
	"refused":        "slips that ran and could tell (S1 pass or fail)",
	"on_stderr":      "refused slips (S2 pass or fail)",
	"placed_in_head": "refused slips that can be named or placed: every file slip, and argument slips with a word to name",
	"fix_passes":     "refused slips whose fix was judged (S5 pass or fail; a fix not run is ?)",
}

func (g *Group) finish() {
	g.Headline = Headline{
		Refused:      g.Scores.S1.share(),
		OnStderr:     g.Scores.S2.share(),
		PlacedInHead: NewShare(g.placedK, g.placedN),
		FixPasses:    g.Scores.S5.share(),
	}
	g.J1 = g.Scores.J1.share()
}

// Build computes the scorecard of scored lines. Tools and kinds are sorted, so the same lines give
// the same bytes.
func Build(lines []score.Line) Scorecard {
	sc := Scorecard{Format: Format, J1Note: score.J1Note, Slips: len(lines)}
	if len(lines) > 0 {
		f := lines[0]
		sc.Lab, sc.OS, sc.Arch, sc.Date, sc.Seed, sc.Max, sc.Fingerprint, sc.Rules = f.Lab, f.OS, f.Arch, f.Date, f.Seed, f.Max, f.Fingerprint, f.Rules
		sc.J1Rule = f.J1.Rule
	}
	tools := map[string]*Tool{}
	kinds := map[string]map[string]*Kind{}
	for _, l := range lines {
		t := tools[l.Tool]
		if t == nil {
			t = &Tool{Tool: l.Tool}
			tools[l.Tool] = t
			kinds[l.Tool] = map[string]*Kind{}
		}
		if l.ToolVersion != "" && !slices.Contains(t.Versions, l.ToolVersion) {
			t.Versions = append(t.Versions, l.ToolVersion)
		}
		if !slices.Contains(t.Cases, l.Case) {
			t.Cases = append(t.Cases, l.Case)
		}
		t.add(l)
		kind := ""
		if l.Slip != nil {
			kind = l.Slip.Kind
		}
		k := kinds[l.Tool][kind]
		if k == nil {
			k = &Kind{Kind: kind}
			kinds[l.Tool][kind] = k
		}
		k.add(l)
	}
	names := make([]string, 0, len(tools))
	for n := range tools {
		names = append(names, n)
	}
	sort.Strings(names)
	order := cases.AllKinds()
	for _, n := range names {
		t := tools[n]
		t.finish()
		sort.Strings(t.Versions)
		sort.Strings(t.Cases)
		var ks []Kind
		for _, k := range kinds[n] {
			k.finish()
			ks = append(ks, *k)
		}
		sort.Slice(ks, func(i, j int) bool {
			a, b := slices.Index(order, ks[i].Kind), slices.Index(order, ks[j].Kind)
			if a != b {
				return a < b
			}
			return ks[i].Kind < ks[j].Kind
		})
		t.Kinds = ks
		sc.Tools = append(sc.Tools, *t)
	}
	return sc
}
