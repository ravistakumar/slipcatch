package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/report"
	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/score"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// Results files (SPEC section 7).
const (
	runsFile      = "runs.jsonl"
	scoresFile    = "scores.jsonl"
	scorecardJSON = "scorecard.json"
	scorecardMD   = "scorecard.md"
	worstMD       = "worst.md"
	rowsDraft     = "rows.draft"
)

// rerunCase is the engine's rerun. Tests replace it to prove what runs and what does not.
var rerunCase = runner.Rerun

// scrubber is the results-privacy writer (A5) every command writes results through.
func (e *Env) scrubber() report.Scrubber { return report.CallerScrubber() }

// marshalLine returns v as one JSON line, HTML characters not escaped.
func marshalLine(v any) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}

// scoreDir reads DIR/runs.jsonl, scores it, and writes DIR/scores.jsonl through the privacy
// writer. It returns the lines. S5's fixes are rerun only for the cases in rerun whose text is the
// stored case's byte for byte (SPEC A10); with rerun nil nothing runs.
func (e *Env) scoreDir(dir string, rerun []*cases.Case, allowCare bool) ([]score.Line, error) {
	f, err := os.Open(filepath.Join(dir, runsFile))
	if err != nil {
		return nil, err
	}
	recs, err := score.ReadRuns(f)
	f.Close()
	if err != nil {
		return nil, err
	}
	o := score.Options{Cases: rerun}
	if rerun != nil {
		var netns *runner.Netns
		o.Rerun = func(ctx context.Context, c *cases.Case, toolSHA string, slips []slip.Slip, fixesFor func(int, []byte) []runner.Fix) (runner.FixRun, []runner.SlipRerun, error) {
			if netns == nil {
				n := runner.ProbeNetns()
				netns = &n
			}
			ro := runner.Options{Lab: Version, GOOS: e.goos(), GOARCH: e.goarch(), AllowCare: allowCare, Netns: *netns}
			return rerunCase(ctx, c, toolSHA, slips, fixesFor, ro)
		}
	}
	lines, err := score.Score(e.Ctx, recs, o)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	for _, l := range lines {
		b, err := marshalLine(l)
		if err != nil {
			return nil, err
		}
		out.Write(b)
	}
	if err := e.scrubber().WriteFile(filepath.Join(dir, scoresFile), out.Bytes()); err != nil {
		return nil, err
	}
	return lines, nil
}

// totalsLine is the last line of run and score.
func totalsLine(t score.Totals) string {
	pass := fmt.Sprintf("%d fixes pass", t.FixesPass)
	if t.FixesPass == 1 {
		pass = "1 fix passes"
	}
	line := fmt.Sprintf("slipcatch: %s on %s, %d refused, %d placed near the slip, %s, %d could not tell",
		count(t.Slips, "slip"), count(t.Tools, "tool"), t.Refused, t.PlacedInHead, pass, t.CouldNotTell)
	if t.NotRerun > 0 {
		fixes := "fixes"
		if t.NotRerun == 1 {
			fixes = "fix"
		}
		line += fmt.Sprintf("; %d %s not judged: not rerun (score DIR --rerun CASES reruns them)", t.NotRerun, fixes)
	}
	return line
}

func scoreCmd(e *Env, args []string) int {
	const usage = "score DIR [--rerun CASES...] [--allow-care]"
	fset := flags("score")
	rerun := fset.Bool("rerun", false, "rerun S5's fixes of the cases in the case files named after DIR")
	fset.Bool("no-rerun", false, "kept so old commands work: score runs nothing unless given --rerun")
	allowCare := fset.Bool("allow-care", false, "rerun fixes of cases marked care: yes")
	pos, code, done := e.parseOrRefuse("score", usage, fset, args)
	if done {
		return code
	}
	if len(pos) == 0 {
		return e.usageError("score", "name one results folder that holds runs.jsonl; usage: slipcatch %s", usage)
	}
	if len(pos) > 1 && !*rerun {
		return e.usageError("score", "name one results folder; to rerun fixes, put --rerun before the case files; usage: slipcatch %s", usage)
	}
	if *rerun && len(pos) == 1 {
		return e.usageError("score", "name the case files to rerun after --rerun, such as cases/; usage: slipcatch %s", usage)
	}
	dir := pos[0]
	if _, err := os.Stat(filepath.Join(dir, runsFile)); err != nil {
		return e.usageError("score", "name a results folder that holds runs.jsonl (slipcatch run writes one); %v", err)
	}
	var named []*cases.Case
	if *rerun {
		all, problems, code, done := e.load("score", pos[1:])
		if done {
			return code
		}
		if len(problems) > 0 {
			return e.refuseProblems("rerunning fixes", all, problems)
		}
		named = all
	}
	lines, err := e.scoreDir(dir, named, *allowCare)
	if err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch: could not score %s: %v\n", dir, err)
		return exitUnsure
	}
	t := score.Count(lines)
	fmt.Fprintln(e.Stdout, totalsLine(t))
	if t.CouldNotTell > 0 {
		return exitUnsure
	}
	return exitOK
}

// readScored reads DIR's runs and scores and checks that the scores belong to the runs.
func readScored(dir string) ([]runner.Record, []score.Line, error) {
	f, err := os.Open(filepath.Join(dir, runsFile))
	if err != nil {
		return nil, nil, err
	}
	recs, err := score.ReadRuns(f)
	f.Close()
	if err != nil {
		return nil, nil, err
	}
	g, err := os.Open(filepath.Join(dir, scoresFile))
	if err != nil {
		return nil, nil, err
	}
	lines, err := score.ReadLines(g)
	g.Close()
	if err != nil {
		return nil, nil, err
	}
	slips := 0
	for _, r := range recs {
		if r.Role == runner.RoleSlip {
			slips++
			if len(lines) > 0 && r.Fingerprint != lines[0].Fingerprint {
				return nil, nil, fmt.Errorf("%s does not belong to %s (another slip list); run slipcatch score %s", scoresFile, runsFile, dir)
			}
		}
	}
	if slips != len(lines) {
		return nil, nil, fmt.Errorf("%s has %d lines for %d slips in %s; run slipcatch score %s", scoresFile, len(lines), slips, runsFile, dir)
	}
	return recs, lines, nil
}

func reportCmd(e *Env, args []string) int {
	const usage = "report DIR [--out DIR]"
	fset := flags("report")
	outDir := fset.String("out", "", "folder for the report files (default: DIR)")
	pos, code, done := e.parseOrRefuse("report", usage, fset, args)
	if done {
		return code
	}
	if len(pos) != 1 {
		return e.usageError("report", "name one results folder that holds runs.jsonl and scores.jsonl; usage: slipcatch %s", usage)
	}
	dir := pos[0]
	for _, name := range []string{runsFile, scoresFile} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			return e.usageError("report", "name a results folder that holds %s (run and score write it); %v", name, err)
		}
	}
	out := *outDir
	if out == "" {
		out = dir
	}
	// A5: refuse a folder that still holds a private path.
	problems, err := report.CheckPrivate(dir, os.Getenv("HOME"))
	if err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch: could not read %s: %v\n", dir, err)
		return exitUnsure
	}
	if len(problems) > 0 {
		for _, p := range problems {
			p.File = filepath.ToSlash(filepath.Join(dir, p.File))
			fmt.Fprintln(e.Stdout, p.Error())
		}
		fmt.Fprintf(e.Stdout, "slipcatch: report refused: %s in %s hold a private path [%s]\n", count(len(problems), "line"), dir, report.CodePrivate)
		return exitUnsure
	}
	recs, lines, err := readScored(dir)
	if err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch: could not report on %s: %v\n", dir, err)
		return exitUnsure
	}
	sc := report.Build(lines)
	ix := report.IndexRuns(recs)
	js, err := json.MarshalIndent(sc, "", "  ")
	if err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch: could not write the scorecard: %v\n", err)
		return exitUnsure
	}
	rows, n := report.Rows(sc, lines, ix)
	if err := os.MkdirAll(out, 0o755); err != nil {
		return e.usageError("report", "give --out a folder that can be made; %v", err)
	}
	w := e.scrubber()
	for _, f := range []struct {
		name string
		data []byte
	}{
		{scorecardJSON, append(js, '\n')},
		{scorecardMD, []byte(report.Markdown(sc))},
		{worstMD, []byte(report.Worst(sc, lines, ix))},
		{rowsDraft, []byte(rows)},
	} {
		if err := w.WriteFile(filepath.Join(out, f.name), f.data); err != nil {
			fmt.Fprintf(e.Stdout, "slipcatch: could not write %s: %v\n", f.name, err)
			return exitUnsure
		}
	}
	t := score.Count(lines)
	fmt.Fprintf(e.Stdout, "slipcatch: report on %s on %s written to %s: %s, %s, %s, %s with %s\n",
		count(t.Slips, "slip"), count(t.Tools, "tool"), out, scorecardJSON, scorecardMD, worstMD, rowsDraft, count(n, "draft row"))
	return exitOK
}

// scorecardOf reads DIR's scores.jsonl and builds its scorecard.
func scorecardOf(dir string) (report.Scorecard, error) {
	f, err := os.Open(filepath.Join(dir, scoresFile))
	if err != nil {
		return report.Scorecard{}, err
	}
	defer f.Close()
	lines, err := score.ReadLines(f)
	if err != nil {
		return report.Scorecard{}, err
	}
	return report.Build(lines), nil
}

func compareCmd(e *Env, args []string) int {
	const usage = "compare DIR_A DIR_B [--fail-on PCT]"
	fset := flags("compare")
	failOn := fset.String("fail-on", "", "exit 1 when a headline share drops by more than PCT points")
	pos, code, done := e.parseOrRefuse("compare", usage, fset, args)
	if done {
		return code
	}
	if len(pos) != 2 {
		return e.usageError("compare", "name two results folders, the old one first; usage: slipcatch %s", usage)
	}
	limit := -1.0
	if *failOn != "" {
		v, err := strconv.ParseFloat(*failOn, 64)
		if err != nil || v < 0 || v > 100 {
			return e.usageError("compare", "give --fail-on a number of points from 0 to 100, such as 5; %q is not one", *failOn)
		}
		limit = v
	}
	var cards [2]report.Scorecard
	for i, dir := range pos {
		sc, err := scorecardOf(dir)
		if errors.Is(err, fs.ErrNotExist) {
			return e.usageError("compare", "name results folders that hold scores.jsonl (slipcatch score writes one); %v", err)
		}
		if err != nil {
			fmt.Fprintf(e.Stdout, "slipcatch: could not read %s: %v\n", dir, err)
			return exitUnsure
		}
		cards[i] = sc
	}
	changes := report.Compare(cards[0], cards[1], limit)
	fmt.Fprintln(e.Stdout, "Each share is k of n; both folders count n by the same rule, and a slip that could not tell (?) is in no n:")
	for _, name := range report.ShareNames {
		fmt.Fprintf(e.Stdout, "  %s: n = %s\n", name, report.Bases[name])
	}
	compared, dropped := 0, 0
	for _, c := range changes {
		fmt.Fprintln(e.Stdout, c.String())
		if c.Skipped == "" {
			compared++
		}
		if c.Dropped {
			dropped++
		}
	}
	tools := map[string]bool{}
	var oneSide []string
	for _, c := range changes {
		if tools[c.Tool] {
			continue
		}
		tools[c.Tool] = true
		switch c.Skipped {
		case "only in A":
			oneSide = append(oneSide, c.Tool+" only in "+pos[0])
		case "only in B":
			oneSide = append(oneSide, c.Tool+" only in "+pos[1])
		}
	}
	switch {
	case limit < 0:
		fmt.Fprintf(e.Stdout, "slipcatch: compared %s on %s; no --fail-on threshold set\n", count(compared, "share"), count(len(tools), "tool"))
		return exitOK
	case dropped > 0:
		fmt.Fprintf(e.Stdout, "slipcatch: FAILED: %d of %s dropped by more than %s points\n", dropped, count(compared, "share"), *failOn)
		return exitFail
	case compared == 0:
		// A gate that compared nothing passed nothing (R1 M3): no tool or share is on both sides.
		fmt.Fprintf(e.Stdout, "slipcatch: could not tell: compared 0 shares, so --fail-on %s checked nothing; no tool has data in both folders\n", *failOn)
		return exitUnsure
	case len(oneSide) > 0:
		// A tool that is on one side only was dropped or added: the gate cannot pass it (SPEC A21).
		are := fmt.Sprintf("%d tools are", len(oneSide))
		if len(oneSide) == 1 {
			are = "1 tool is"
		}
		fmt.Fprintf(e.Stdout, "slipcatch: FAILED: %s on one side only: %s\n", are, strings.Join(oneSide, "; "))
		return exitFail
	default:
		fmt.Fprintf(e.Stdout, "slipcatch: compared %s on %s, none dropped by more than %s points\n", count(compared, "share"), count(len(tools), "tool"), *failOn)
		return exitOK
	}
}
