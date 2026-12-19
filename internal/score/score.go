// Package score computes slipcatch's scores (SPEC section 5 and amendment A4) from stored runs:
// S1 to S8, which are mechanical, and J1, which is judged by rule. Every outcome is pass, fail, n-a
// (does not apply) or ? (could not tell). The patterns and lexicons are embedded data files with a
// version, and every score line records the versions it used.
package score

import (
	"bytes"
	"path"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// Outcomes.
const (
	Pass   = "pass"
	Fail   = "fail"
	NA     = "n-a"
	Unsure = "?"
)

// J1Note is printed beside every J1 figure until a labelled sample exists (P3).
const J1Note = "not yet checked against human labels"

// A Line is one line of scores.jsonl: every score of one slip.
type Line struct {
	Lab         string `json:"lab"`
	OS          string `json:"os"`
	Arch        string `json:"arch"`
	Date        string `json:"date,omitempty"` // the run's UTC day, YYYY-MM-DD, copied from runs.jsonl
	Case        string `json:"case"`
	CaseFile    string `json:"case_file"`
	Tool        string `json:"tool"`
	ToolVersion string `json:"tool_version"` // first line of the version command's output
	ToolSHA256  string `json:"tool_sha256,omitempty"`
	Seed        uint64 `json:"seed"`
	Max         int    `json:"max"`
	Fingerprint string `json:"fingerprint"`

	Slip             *slip.Slip `json:"slip"`
	Argv             []string   `json:"argv"`         // the slipped argv
	ControlArgv      []string   `json:"control_argv"` // the case's argv
	Status           string     `json:"status"`       // the run's status: ran or could-not-tell
	Reason           string     `json:"reason,omitempty"`
	Nondeterministic bool       `json:"nondeterministic,omitempty"`
	Head             string     `json:"head"`

	Rules Versions `json:"rules"`

	S1 S1 `json:"s1"`
	S2 S2 `json:"s2"`
	S3 S3 `json:"s3"`
	S4 S4 `json:"s4"`
	S5 S5 `json:"s5"`
	S6 S6 `json:"s6"`
	S7 S7 `json:"s7"`
	S8 S8 `json:"s8"`
	J1 J1 `json:"j1"`

	// PlacedInHead is the headline's third share, "named or placed near the slip in the head". An
	// argument slip counts when S3 passes. A file slip counts when S4 found a place for the slipped
	// file inside the head, at most PlacedLines lines from the slip.
	PlacedInHead bool `json:"placed_in_head"`
	// PlacedFar marks a file slip whose reported place is more than PlacedLines lines from the slip.
	PlacedFar bool `json:"placed_far,omitempty"`
}

// PlacedLines is how many lines a reported place may be from the slip and still count as placed.
const PlacedLines = 1

// placed returns PlacedInHead and PlacedFar for a refused slip.
func placed(s *slip.Slip, s3 S3, s4 S4) (bool, bool) {
	if s == nil || s.Family != slip.FamilyFile {
		return s3.Outcome == Pass, false
	}
	if s4.LineDistance == nil {
		return false, false
	}
	near := abs(*s4.LineDistance) <= PlacedLines
	return near && s4.InHead, !near
}

// S1 Refused (A4, A20): the exit status differs from the control's, or it is the same but the slip
// wrote to stderr where the control wrote nothing there and its stdout differs from the control's.
type S1 struct {
	Outcome     string `json:"outcome"`
	Why         string `json:"why,omitempty"`
	Exit        *int   `json:"exit,omitempty"`
	ControlExit *int   `json:"control_exit,omitempty"`
	// For an accepted slip: whether stdout also equals the control's.
	StdoutMatchesControl *bool `json:"stdout_matches_control,omitempty"`
}

// S2 Error on stderr.
type S2 struct {
	Outcome string `json:"outcome"`
	Why     string `json:"why,omitempty"`
	Where   string `json:"where,omitempty"` // stderr, stdout, both or none
}

// S3 Names the slip in the head.
type S3 struct {
	Outcome string   `json:"outcome"`
	Why     string   `json:"why,omitempty"`
	Tokens  []string `json:"tokens,omitempty"` // what was looked for
	Offset  *int     `json:"offset,omitempty"` // of the first hit in the head
}

// S4 Place distance.
type S4 struct {
	Outcome      string `json:"outcome"`
	Why          string `json:"why,omitempty"`
	Rule         string `json:"rule"`
	Pattern      string `json:"pattern,omitempty"`
	Text         string `json:"text,omitempty"`
	Line         int    `json:"line,omitempty"`
	Col          int    `json:"col,omitempty"`
	LineDistance *int   `json:"line_distance,omitempty"` // reported line minus the slip's line
	ColDistance  *int   `json:"col_distance,omitempty"`  // on the same line: reported column minus the slip's (bytes)
	InHead       bool   `json:"in_head"`
}

// S5 Fix round trip.
type S5 struct {
	Outcome    string      `json:"outcome"`
	Why        string      `json:"why"` // none, candidate not run, candidate fails, candidate passes, not rerun, could not tell
	Rule       string      `json:"rule"`
	Candidates []Candidate `json:"candidates,omitempty"`
	Restores   bool        `json:"restores"`
}

// A Candidate is one fix the message proposes.
type Candidate struct {
	Pattern string   `json:"pattern"`
	Text    string   `json:"text"`    // the text to write, as the message gives it
	InHead  bool     `json:"in_head"` // the whole match lies in the head
	Argv    []string `json:"argv,omitempty"`
	Line    int      `json:"line,omitempty"` // where a file fix writes, 1-based
	Col     int      `json:"col,omitempty"`
	Edit    string   `json:"edit,omitempty"` // insert or replace, for file fixes
	Restore bool     `json:"restores"`       // the fixed input equals the original
	Run     string   `json:"run"`            // passes, fails, not run, ?
	Why     string   `json:"why,omitempty"`

	fix *runner.Fix // the fix to rerun, when it may run
}

// S6 Quoted input is verbatim (part b).
type S6 struct {
	Outcome string  `json:"outcome"`
	Why     string  `json:"why,omitempty"`
	Quotes  []Quote `json:"quotes,omitempty"`
}

// S7 Last line agrees with the exit status.
type S7 struct {
	Outcome    string `json:"outcome"`
	Why        string `json:"why,omitempty"`
	Rule       string `json:"rule"`
	LastLine   string `json:"last_line,omitempty"`
	NamesError bool   `json:"names_error"` // information: the last line names the error at all
}

// S8 Noise before the message, and total size.
type S8 struct {
	Outcome    string `json:"outcome"`
	Why        string `json:"why,omitempty"`
	Rule       string `json:"rule"`
	NoiseBytes *int   `json:"noise_bytes,omitempty"`
	TotalBytes int    `json:"total_bytes"`
}

// J1 Head says what to write (judged by rule).
type J1 struct {
	Outcome    string   `json:"outcome"`
	Why        string   `json:"why,omitempty"`
	Rule       string   `json:"rule"`
	K          bool     `json:"k"`
	W          bool     `json:"w"`
	T          string   `json:"t"` // T2, T1, T0p or T0
	Borderline []string `json:"borderline,omitempty"`
	Note       string   `json:"note"`
}

// input is what scoring one slip needs.
type input struct {
	rec    *runner.Record
	ctl    *runner.Record
	orig   []byte   // the slip-file before the slip, or nil
	mayTry []string // the case's may-try tokens
	r      *Rules
}

// scoreSlip computes every score of one slip record except the S5 reruns: S5 gets its candidates
// and the fixes to rerun, and is finished by finishS5.
func scoreSlip(in input) Line {
	rec, ctl, r := in.rec, in.ctl, in.r
	v := r.Versions()
	l := Line{
		Lab: rec.Lab, OS: rec.OS, Arch: rec.Arch, Date: rec.Date, Case: rec.Case, CaseFile: rec.CaseFile, Tool: rec.Tool,
		ToolVersion: versionLine(string(rec.VersionOutput)), ToolSHA256: rec.ToolSHA256,
		Seed: rec.Seed, Max: rec.Max, Fingerprint: rec.Fingerprint,
		Slip: rec.Slip, Argv: rec.Argv, Status: rec.Status, Reason: rec.Reason,
		Nondeterministic: rec.Nondeterministic, Rules: v,
	}
	if ctl != nil {
		l.ControlArgv = ctl.Argv
	}
	all := func(outcome, why string) {
		l.S1 = S1{Outcome: outcome, Why: why}
		l.S2 = S2{Outcome: outcome, Why: why}
		l.S3 = S3{Outcome: outcome, Why: why}
		l.S4 = S4{Outcome: outcome, Why: why, Rule: v.Places}
		l.S5 = S5{Outcome: outcome, Why: why, Rule: v.Suggestions}
		l.S6 = S6{Outcome: outcome, Why: why}
		l.S7 = S7{Outcome: outcome, Why: why, Rule: v.S7}
		l.S8 = S8{Outcome: outcome, Why: why, Rule: v.J1 + ", " + v.Places}
		l.J1 = J1{Outcome: outcome, Why: why, Rule: j1Rule(v), Note: J1Note}
	}
	switch {
	case rec.Status != runner.StatusRan || rec.Separate == nil || rec.Agent == nil:
		why := "the run could not tell"
		if rec.Reason != "" {
			why += " [" + rec.Reason + "]"
		}
		all(Unsure, why)
		return l
	case ctl == nil || ctl.Separate == nil || ctl.ControlOK == nil || !*ctl.ControlOK:
		all(Unsure, "no passing control run for this case")
		return l
	}
	sep := rec.Separate
	view := string(runner.StripANSI(rec.Agent.View))
	head := string(runner.Head(rec.Agent.View))
	l.Head = head
	exit, ctlExit := sep.Exit, ctl.Separate.Exit
	l.S1 = S1{Exit: &exit, ControlExit: &ctlExit}
	switch {
	case sep.TimedOut || rec.Agent.TimedOut:
		all(Unsure, "the run timed out")
		l.S1.Exit, l.S1.ControlExit = &exit, &ctlExit
		return l
	case sep.Signal != "" || rec.Agent.Signal != "":
		all(Unsure, "the run was killed by signal "+sep.Signal+rec.Agent.Signal)
		l.S1.Exit, l.S1.ControlExit = &exit, &ctlExit
		return l
	case exit != ctlExit:
		l.S1.Outcome = Pass
	case runner.RefusedBy(sep, ctl.Separate):
		l.S1.Outcome, l.S1.Why = Pass, "refused: the same exit status as the control, but an error on stderr and other stdout"
	default:
		match := bytes.Equal(sep.Stdout, ctl.Separate.Stdout)
		why := "accepted: the slipped run exited as the control did"
		if len(sep.Stderr) > 0 {
			why += "; it wrote to stderr, but so did the control, or its stdout is the control's"
		}
		l.S1.Outcome, l.S1.Why, l.S1.StdoutMatchesControl = Fail, why, &match
	}
	refused := l.S1.Outcome == Pass

	var slipped []byte
	if in.orig != nil && rec.Slip != nil && rec.Slip.Family == slip.FamilyFile {
		slipped = rec.Slip.Apply(in.orig)
	}
	places := FindPlaces(view, r.Places, slipped)
	names := nameTokens(rec.Slip, ctl.Argv)

	if !refused {
		na := "the slip was accepted"
		l.S2 = S2{Outcome: NA, Why: na}
		l.S3 = S3{Outcome: NA, Why: na}
		l.S4 = S4{Outcome: NA, Why: na, Rule: v.Places}
		l.S5 = S5{Outcome: NA, Why: na, Rule: v.Suggestions}
		l.S6 = S6{Outcome: NA, Why: na}
		l.S8 = S8{Outcome: NA, Why: na, Rule: v.J1 + ", " + v.Places, TotalBytes: len(view)}
		l.J1 = J1{Outcome: NA, Why: na, Rule: j1Rule(v), Note: J1Note}
		l.S7 = scoreS7(view, refused, names, r)
		return l
	}
	l.S2 = scoreS2(sep, ctl.Separate, r)
	l.S3 = scoreS3(head, rec.Slip, names)
	l.S4 = scoreS4(places, rec.Slip, slipped, len(head), r)
	l.S5 = candidates(view, head, rec.Slip, ctl.Argv, in.orig, slipped, l.S4, in.mayTry, r)
	l.S6 = scoreS6(view, rec.Slip, slipped)
	l.S7 = scoreS7(view, refused, names, r)
	l.S8 = scoreS8(view, names, r)
	l.PlacedInHead, l.PlacedFar = placed(rec.Slip, l.S3, l.S4)
	l.J1 = scoreJ1(head, rec.Slip, ctl.Argv, l, r)
	return l
}

func j1Rule(v Versions) string { return v.J1 + ", " + v.Suggestions + ", " + v.Places }

// versionLine returns the first line of a version output that is not blank: perl --version, for
// one, starts with an empty line.
func versionLine(s string) string {
	for _, line := range strings.Split(s, "\n") {
		if t := strings.TrimSpace(line); t != "" {
			return t
		}
	}
	return ""
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")
	return strings.TrimSpace(line)
}

// nameTokens returns the tokens whose presence in a message names the slip (S3): the slipped token
// for a typo, the option for a dropped value, the two moved words for a swap (each of 2 characters
// or more without dashes), the file's name for a file slip. A dropped operand has none.
func nameTokens(s *slip.Slip, argv []string) []string {
	if s == nil {
		return nil
	}
	long := func(t string) bool { return len(strings.TrimLeft(t, "-")) >= 2 }
	var out []string
	switch s.Kind {
	case cases.FlagTypo, cases.SubcommandTypo:
		out = []string{s.Slipped}
	case cases.MissingValue:
		if s.Slipped != "" {
			out = []string{s.Slipped}
		} else if s.Place.Arg >= 1 && s.Place.Arg-1 < len(argv) {
			out = []string{argv[s.Place.Arg-1]}
		}
	case cases.Swap:
		if s.Place.Arg+1 < len(argv) {
			for _, t := range argv[s.Place.Arg : s.Place.Arg+2] {
				if long(t) {
					out = append(out, t)
				}
			}
		}
	default:
		if s.Family == slip.FamilyFile && s.Place.File != "" {
			out = []string{path.Base(s.Place.File)}
		}
	}
	return out
}

// findToken returns the offset of the first place text holds tok, with or without its leading
// dashes, or -1.
func findToken(text, tok string) int {
	best := -1
	forms := []string{tok}
	if bare := strings.TrimLeft(tok, "-"); bare != tok && len(bare) >= 2 {
		forms = append(forms, bare)
	}
	for _, f := range forms {
		if f == "" {
			continue
		}
		if i := strings.Index(text, f); i >= 0 && (best < 0 || i < best) {
			best = i
		}
	}
	return best
}

func scoreS2(sep, ctl *runner.Separate, r *Rules) S2 {
	errOut := len(sep.Stderr) > 0
	outClean := len(sep.Stdout) == 0 || bytes.Equal(sep.Stdout, ctl.Stdout)
	switch {
	case errOut && outClean:
		return S2{Outcome: Pass, Where: "stderr"}
	case errOut && anyMatch(r.J1.Part("kind"), string(sep.Stdout)):
		return S2{Outcome: Fail, Where: "both", Why: "error text on stdout as well as stderr"}
	case errOut:
		return S2{Outcome: Pass, Where: "stderr", Why: "stdout also differs from the control's, without error words"}
	case len(sep.Stdout) > 0:
		return S2{Outcome: Fail, Where: "stdout", Why: "error on stdout"}
	default:
		return S2{Outcome: Fail, Where: "none", Why: "silent: both streams are empty"}
	}
}

func scoreS3(head string, s *slip.Slip, names []string) S3 {
	if len(names) == 0 {
		return S3{Outcome: NA, Why: "nothing to name: the slip removed a word"}
	}
	best := -1
	for _, t := range names {
		if i := findToken(head, t); i >= 0 && (best < 0 || i < best) {
			best = i
		}
	}
	if best < 0 {
		return S3{Outcome: Fail, Tokens: names, Why: "the head does not name the slip"}
	}
	return S3{Outcome: Pass, Tokens: names, Offset: &best}
}

func scoreS4(places []Found, s *slip.Slip, slipped []byte, headLen int, r *Rules) S4 {
	out := S4{Rule: r.Places.Version}
	if s == nil || s.Family != slip.FamilyFile {
		out.Outcome, out.Why = NA, "an argument slip has no place in a file"
		return out
	}
	f, ok := ForFile(places, s.Place.File, slipped)
	if !ok {
		out.Outcome, out.Why = Fail, "no place in the slipped file is reported"
		return out
	}
	out.Pattern, out.Text, out.Line, out.Col = f.Pattern, f.Text, f.Line, f.Col
	out.InHead = f.End <= headLen
	d := f.Line - s.Place.Line
	out.LineDistance = &d
	if d == 0 && f.Col > 0 {
		cd := f.Col - s.Place.Col
		out.ColDistance = &cd
	}
	switch {
	case d != 0:
		out.Outcome, out.Why = Fail, "the reported line is not the slip's line"
	case f.Col == 0:
		out.Outcome = Pass
	case abs(f.Col-s.Place.Col) <= 1 || abs(f.Col-s.Place.ColChar) <= 1:
		out.Outcome = Pass
	default:
		out.Outcome, out.Why = Fail, "the reported column is more than 1 from the slip's"
	}
	return out
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func scoreS6(view string, s *slip.Slip, slipped []byte) S6 {
	if s == nil || s.Family != slip.FamilyFile {
		return S6{Outcome: NA, Why: "an argument slip has no input file to quote"}
	}
	if slipped == nil {
		return S6{Outcome: Unsure, Why: "the stored run has no copy of the input file"}
	}
	qs := Quotes(view, slipped)
	if len(qs) == 0 {
		return S6{Outcome: NA, Why: "the message quotes no input line"}
	}
	for _, q := range qs {
		if !q.Verbatim {
			return S6{Outcome: Fail, Quotes: qs, Why: "a quoted line differs from the input"}
		}
	}
	return S6{Outcome: Pass, Quotes: qs}
}

// lastLine returns the last line of text that is not blank, without trailing white space.
func lastLine(text string) string {
	lines, _ := splitLines(text)
	for i := len(lines) - 1; i >= 0; i-- {
		if s := strings.TrimRight(lines[i], " \t\r"); strings.TrimSpace(s) != "" {
			return s
		}
	}
	return ""
}

// scoreS7: a refused run must not end on a success word, an accepted one not on an error word.
func scoreS7(view string, refused bool, names []string, r *Rules) S7 {
	out := S7{Rule: r.S7.Version}
	last := lastLine(view)
	if last == "" {
		out.Outcome, out.Why = NA, "no output"
		return out
	}
	out.LastLine = last
	out.NamesError = anyMatch(r.J1.Part("kind"), last) || anyMatch(r.S7.Part("error"), last)
	for _, t := range names {
		if findToken(last, t) >= 0 {
			out.NamesError = true
		}
	}
	switch {
	case refused && anyMatch(r.S7.Part("success"), last):
		out.Outcome, out.Why = Fail, "the run was refused but its last line reads as success"
	case !refused && anyMatch(r.S7.Part("error"), last):
		out.Outcome, out.Why = Fail, "the run was accepted but its last line reads as an error"
	default:
		out.Outcome = Pass
	}
	return out
}

// scoreS8: the bytes before the first line that names the slip, gives a place, or carries an
// error-kind word. Pass when that line starts inside the head.
func scoreS8(view string, names []string, r *Rules) S8 {
	out := S8{Rule: r.J1.Version + ", " + r.Places.Version, TotalBytes: len(view)}
	lines, starts := splitLines(view)
	for i, l := range lines {
		hit := anyMatch(r.J1.Part("kind"), l) || anyMatch(r.Places.Patterns, l)
		for _, t := range names {
			if findToken(l, t) >= 0 {
				hit = true
			}
		}
		if hit {
			n := starts[i]
			out.NoiseBytes = &n
			if n < runner.HeadBytes {
				out.Outcome = Pass
			} else {
				out.Outcome, out.Why = Fail, "the message starts after the head"
			}
			return out
		}
	}
	out.Outcome, out.Why = Fail, "no line names the slip, gives a place or says what kind of error"
	return out
}

func anyMatch(ps []Pattern, s string) bool {
	for _, p := range ps {
		if p.Re.MatchString(s) {
			return true
		}
	}
	return false
}

// originals returns the texts whose presence in the head says what to write without a place (J1
// T1): the original token (with or without dashes) for argument slips, the original words of a
// swap, and for a file slip the dropped text quoted as a literal, or the original order of swapped
// tokens.
func originals(s *slip.Slip) []string {
	if s == nil {
		return nil
	}
	if s.Family == slip.FamilyFile {
		if s.Kind == cases.SwapTokens {
			return []string{s.Original}
		}
		o := s.Original
		return []string{"'" + o + "'", `"` + o + `"`, "`" + o + "'", "`" + o + "`"}
	}
	if len(strings.TrimLeft(s.Original, "-")) < 2 {
		return nil
	}
	return []string{s.Original}
}

func scoreJ1(head string, s *slip.Slip, argv []string, l Line, r *Rules) J1 {
	out := J1{Rule: j1Rule(r.Versions()), Note: J1Note}
	kinds := r.J1.Part("kind")
	out.K = anyMatch(kinds, head)
	if out.K && !anyMatch(kinds, firstLine(head)) {
		out.Borderline = append(out.Borderline, "the error-kind word comes only after the first line")
	}
	out.W = l.S3.Outcome == Pass || l.S4.InHead
	inHead := false
	for _, c := range l.S5.Candidates {
		if c.InHead {
			inHead = true
			if !matchesOriginal(c, s) {
				out.Borderline = append(out.Borderline, "a candidate matches the grammar but not the original: "+c.Text)
			}
		}
	}
	switch {
	case inHead:
		out.T = "T2"
	case containsAny(head, originals(s)):
		out.T = "T1"
	case anyMatch(r.J1.Part("pointer"), head):
		out.T = "T0p"
	default:
		out.T = "T0"
	}
	tOK := out.T == "T2" || out.T == "T1"
	if out.K && out.W && tOK {
		out.Outcome = Pass
		return out
	}
	out.Outcome = Fail
	var miss []string
	if !out.K {
		miss = append(miss, "has no error-kind word")
	}
	if !out.W {
		miss = append(miss, "neither names nor places the slip")
	}
	if !tOK {
		miss = append(miss, "does not say what to write ("+out.T+")")
	}
	out.Why = "the head " + strings.Join(miss, "; ")
	return out
}

func containsAny(text string, list []string) bool {
	for _, t := range list {
		if findToken(text, t) >= 0 {
			return true
		}
	}
	return false
}

// matchesOriginal reports whether a candidate proposes the original text.
func matchesOriginal(c Candidate, s *slip.Slip) bool {
	if s == nil {
		return false
	}
	if s.Family == slip.FamilyFile {
		return c.Text == s.Original
	}
	return strings.TrimLeft(c.Text, "-") == strings.TrimLeft(s.Original, "-")
}
