// Package table writes slipcatch's public table pages from committed results folders (SPEC section
// 8): one page per tool (docs/tools/<tool>.md), docs/table.md with one row per tool and system, and
// docs/table.json with the same data. The figures come from report.Build, the same code that writes
// each folder's scorecard, so a page and its scorecard cannot disagree. The output depends only on
// the stored results, so a check can compare it byte for byte.
package table

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/report"
	"github.com/ravistakumar/slipcatch/internal/score"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// Files a results folder holds (SPEC section 7).
const (
	RunsFile      = "runs.jsonl"
	ScoresFile    = "scores.jsonl"
	ScorecardFile = "scorecard.json"
)

// WorstShown is the most distinct messages quoted per tool and system.
const WorstShown = report.WorstPerTool

// Problem codes.
const (
	CodeNoResults = "E-TABLE-NO-RESULTS" // no results folder under the paths given
	CodeNoScores  = "E-TABLE-NO-SCORES"  // a folder has runs.jsonl but no scores.jsonl
	CodeRead      = "E-TABLE-READ"       // a results file could not be read or decoded
	CodeTwice     = "E-TABLE-TWICE"      // two folders hold the same tool on the same system
	CodeName      = "E-TABLE-NAME"       // a tool or system name is not safe as a page name
	CodePrivate   = report.CodePrivate   // a page would quote a private path (SPEC A5)
)

// A Problem stops the table: the pages would be wrong or unsafe.
type Problem struct {
	Code string
	Path string // the folder or file
	Msg  string
}

func (p *Problem) Error() string {
	if p.Path == "" {
		return fmt.Sprintf("%s [%s]", p.Msg, p.Code)
	}
	return fmt.Sprintf("%s: %s [%s]", p.Path, p.Msg, p.Code)
}

// An Entry is one tool on one system: a row of docs/table.md and a section of the tool's page.
type Entry struct {
	Tool         string
	OS           string
	Arch         []string
	ToolVersion  []string
	Date         []string // the runs' recorded dates; empty when the results record none
	Lab          []string // slipcatch versions
	Rules        []string // rule versions, such as "places v1", in a fixed order
	J1Rule       []string // the rule versions J1 names
	Cases        []string
	Sampling     []string // "seed 1, max 20"
	Fingerprints []string
	Folders      []string // the results folders, slash paths

	// Figures is the tool's part of report.Build: counts, headline shares and J1.
	Figures report.Group

	Accepted []Accepted
	Worst    []Message

	lines []score.Line // until finish
}

// An Accepted slip is one the tool took as if nothing were wrong: the same exit status as the
// control. These are findings, shown in their own section.
type Accepted struct {
	Case                 string
	Slip                 string // the slip's ID
	Kind                 string
	Original             string
	Slipped              string
	Argv                 []string // the argv run
	Place                string   // argv[N] or FILE:LINE:COL
	Exit                 *int
	StdoutMatchesControl *bool
}

// A Message is one distinct head of a refused slip that scored badly, with every slip that gave it.
type Message struct {
	Head     string
	Fails    []string // the scores the worst of its slips failed: J1, S3/S4, S8, S2, S5
	Slips    []string // "case slip-id", worst first
	Kind     string   // of the worst slip
	Original string   // of the worst slip
	Slipped  string   // of the worst slip
	Place    string   // of the worst slip
	Argv     []string // of the worst slip
}

// Load finds every results folder (a folder holding scores.jsonl) under paths and returns one
// Entry per tool and system, sorted by tool, then system.
func Load(paths []string) ([]*Entry, error) {
	var folders []string
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			return nil, err
		}
		err := filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() {
				return nil
			}
			switch {
			case exists(filepath.Join(path, ScoresFile)):
				folders = append(folders, filepath.Clean(path))
			case exists(filepath.Join(path, RunsFile)):
				return &Problem{CodeNoScores, filepath.ToSlash(filepath.Clean(path)), "it holds runs.jsonl but no scores.jsonl; run slipcatch score on it first"}
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	slices.Sort(folders)
	folders = slices.Compact(folders)
	if len(folders) == 0 {
		return nil, &Problem{CodeNoResults, strings.Join(paths, " "), "no folder here holds scores.jsonl; name results folders made by slipcatch run"}
	}
	byKey := map[string]*Entry{}
	owner := map[string]string{} // tool/os -> folder
	for _, dir := range folders {
		slash := filepath.ToSlash(dir)
		lines, err := readScores(filepath.Join(dir, ScoresFile))
		if err != nil {
			return nil, err
		}
		date, err := readDate(dir)
		if err != nil {
			return nil, err
		}
		for _, l := range lines {
			if !safeName.MatchString(l.Tool) || !safeName.MatchString(l.OS) {
				return nil, &Problem{CodeName, slash, fmt.Sprintf("tool %q on system %q cannot name a page; use lower-case letters, digits, '.', '_', '+' or '-'", l.Tool, l.OS)}
			}
			key := l.Tool + "/" + l.OS
			if o, ok := owner[key]; ok && o != slash {
				return nil, &Problem{CodeTwice, slash, fmt.Sprintf("tool %s on %s is also in %s; keep one results folder per tool and system", l.Tool, l.OS, o)}
			}
			owner[key] = slash
			e := byKey[key]
			if e == nil {
				e = &Entry{Tool: l.Tool, OS: l.OS}
				byKey[key] = e
			}
			e.add(l, slash, date)
		}
	}
	out := make([]*Entry, 0, len(byKey))
	for _, e := range byKey {
		e.finish()
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tool != out[j].Tool {
			return out[i].Tool < out[j].Tool
		}
		return out[i].OS < out[j].OS
	})
	return out, nil
}

var safeName = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]*$`)

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func readScores(path string) ([]score.Line, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, &Problem{CodeRead, filepath.ToSlash(path), err.Error()}
	}
	defer f.Close()
	var out []score.Line
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for n := 1; sc.Scan(); n++ {
		if len(bytes.TrimSpace(sc.Bytes())) == 0 {
			continue
		}
		var l score.Line
		if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
			return nil, &Problem{CodeRead, fmt.Sprintf("%s:%d", filepath.ToSlash(path), n), "not a scores.jsonl line: " + err.Error()}
		}
		out = append(out, l)
	}
	if err := sc.Err(); err != nil {
		return nil, &Problem{CodeRead, filepath.ToSlash(path), err.Error()}
	}
	return out, nil
}

// readDate returns the date the run recorded: the "date" field of scorecard.json, or failing that
// the first "date" field in runs.jsonl. It is "" when neither records one.
func readDate(dir string) (string, error) {
	var v struct {
		Date string `json:"date"`
	}
	card := filepath.Join(dir, ScorecardFile)
	if b, err := os.ReadFile(card); err == nil {
		if err := json.Unmarshal(b, &v); err != nil {
			return "", &Problem{CodeRead, filepath.ToSlash(card), "not a scorecard: " + err.Error()}
		}
		if v.Date != "" {
			return v.Date, nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", &Problem{CodeRead, filepath.ToSlash(card), err.Error()}
	}
	runs := filepath.Join(dir, RunsFile)
	f, err := os.Open(runs)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	} else if err != nil {
		return "", &Problem{CodeRead, filepath.ToSlash(runs), err.Error()}
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 1<<20), 64<<20)
	for sc.Scan() {
		v.Date = ""
		if json.Unmarshal(sc.Bytes(), &v) == nil && v.Date != "" {
			return v.Date, nil
		}
	}
	if err := sc.Err(); err != nil {
		return "", &Problem{CodeRead, filepath.ToSlash(runs), err.Error()}
	}
	return "", nil
}

func (e *Entry) add(l score.Line, folder, date string) {
	addOnce(&e.Folders, folder)
	addOnce(&e.Arch, l.Arch)
	addOnce(&e.ToolVersion, l.ToolVersion)
	addOnce(&e.Lab, l.Lab)
	addOnce(&e.Date, date)
	addOnce(&e.Cases, l.Case)
	addOnce(&e.Sampling, fmt.Sprintf("seed %d, max %d", l.Seed, l.Max))
	addOnce(&e.Fingerprints, l.Fingerprint)
	for _, r := range []string{l.Rules.Places, l.Rules.Suggestions, l.Rules.S7, l.Rules.J1} {
		addOnce(&e.Rules, r)
	}
	addOnce(&e.J1Rule, l.J1.Rule)
	e.lines = append(e.lines, l)
}

func addOnce(list *[]string, s string) {
	if s != "" && !slices.Contains(*list, s) {
		*list = append(*list, s)
	}
}

// finish computes the figures, the accepted slips and the worst messages.
func (e *Entry) finish() {
	for _, list := range [][]string{e.Arch, e.ToolVersion, e.Date, e.Lab, e.J1Rule, e.Cases, e.Sampling, e.Fingerprints, e.Folders} {
		slices.Sort(list)
	}
	slices.SortStableFunc(e.Rules, func(a, b string) int { return ruleRank(a) - ruleRank(b) })
	sort.SliceStable(e.lines, func(i, j int) bool {
		a, b := e.lines[i], e.lines[j]
		if a.Case != b.Case {
			return a.Case < b.Case
		}
		return slipID(a) < slipID(b)
	})
	if sc := report.Build(e.lines); len(sc.Tools) == 1 {
		e.Figures = sc.Tools[0].Group
	}
	for _, l := range e.lines {
		if l.S1.Outcome == score.Fail && l.Slip != nil {
			e.Accepted = append(e.Accepted, Accepted{
				Case: l.Case, Slip: l.Slip.ID, Kind: l.Slip.Kind, Original: l.Slip.Original, Slipped: l.Slip.Slipped,
				Argv: l.Argv, Place: place(l.Slip), Exit: l.S1.Exit, StdoutMatchesControl: l.S1.StdoutMatchesControl,
			})
		}
	}
	e.Worst = worst(e.lines)
	e.lines = nil
}

// ruleRank orders rule versions as scorecard.md does: places, suggestions, s7, j1, then others.
func ruleRank(s string) int {
	for i, p := range []string{"places ", "suggestions ", "s7 ", "j1 "} {
		if strings.HasPrefix(s, p) {
			return i
		}
	}
	return 4
}

func slipID(l score.Line) string {
	if l.Slip == nil {
		return ""
	}
	return l.Slip.ID
}

func place(s *slip.Slip) string {
	if s.Family == slip.FamilyFile {
		return fmt.Sprintf("%s:%d:%d", s.Place.File, s.Place.Line, s.Place.Col)
	}
	return fmt.Sprintf("argv[%d]", s.Place.Arg)
}

// fails lists, in a fixed order, the scores a refused slip failed that make its message less
// useful to an agent.
func fails(l score.Line) []string {
	var out []string
	if l.J1.Outcome == score.Fail {
		out = append(out, "J1")
	}
	if !l.PlacedInHead {
		out = append(out, "S3/S4")
	}
	if l.S8.Outcome == score.Fail {
		out = append(out, "S8")
	}
	if l.S2.Outcome == score.Fail {
		out = append(out, "S2")
	}
	if l.S5.Outcome == score.Fail {
		out = append(out, "S5")
	}
	return out
}

// worst returns the distinct heads of refused slips, worst first, at most WorstShown. Slips that
// gave the same head are shown once, under the worst of them. A head whose slips failed none of
// J1, S3/S4, S8, S2 and S5 is not quoted.
func worst(lines []score.Line) []Message {
	var refused []score.Line
	for _, l := range lines {
		if l.S1.Outcome == score.Pass && l.Slip != nil && len(fails(l)) > 0 {
			refused = append(refused, l)
		}
	}
	sort.SliceStable(refused, func(i, j int) bool { return score.Worse(refused[i], refused[j]) })
	var out []Message
	at := map[string]int{}
	for _, l := range refused {
		id := l.Case + " " + l.Slip.ID
		if i, ok := at[l.Head]; ok {
			out[i].Slips = append(out[i].Slips, id)
			continue
		}
		at[l.Head] = len(out)
		out = append(out, Message{
			Head: l.Head, Fails: fails(l), Slips: []string{id}, Kind: l.Slip.Kind, Original: l.Slip.Original,
			Slipped: l.Slip.Slipped, Place: place(l.Slip), Argv: l.Argv,
		})
	}
	if len(out) > WorstShown {
		out = out[:WorstShown]
	}
	return out
}

// Rebase writes each entry's results folders relative to base, the --out folder (the repository
// root), so the pages name them the same way however the folders were given: results, ./results or
// an absolute path. A folder outside base keeps the path as given.
func Rebase(entries []*Entry, base string) {
	absBase, err := filepath.Abs(base)
	if err != nil {
		return
	}
	for _, e := range entries {
		for i, f := range e.Folders {
			abs, err := filepath.Abs(filepath.FromSlash(f))
			if err != nil {
				continue
			}
			rel, err := filepath.Rel(absBase, abs)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				continue
			}
			e.Folders[i] = filepath.ToSlash(rel)
		}
		slices.Sort(e.Folders)
	}
}
