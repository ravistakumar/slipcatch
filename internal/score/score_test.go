package score

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/runner"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

// storedRuns is a real run of the jq cases (slipcatch run cases/jq.cases), kept as a test fixture.
const storedRuns = "../../testdata/runs/jq/runs.jsonl"

func readStored(t *testing.T) []runner.Record {
	t.Helper()
	f, err := os.Open(storedRuns)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	recs, err := ReadRuns(f)
	if err != nil {
		t.Fatal(err)
	}
	return recs
}

func byID(t *testing.T, lines []Line, c, id string) Line {
	t.Helper()
	for _, l := range lines {
		if l.Case == c && l.Slip != nil && l.Slip.ID == id {
			return l
		}
	}
	t.Fatalf("no line for %s %s", c, id)
	return Line{}
}

func TestRulesLoadWithVersions(t *testing.T) {
	r, err := LoadRules()
	if err != nil {
		t.Fatal(err)
	}
	v := r.Versions()
	for _, s := range []string{v.Places, v.Suggestions, v.J1, v.S7} {
		if !strings.Contains(s, " v") {
			t.Errorf("version %q", s)
		}
	}
	if len(r.J1.Part("kind")) == 0 || len(r.J1.Part("pointer")) == 0 || len(r.S7.Part("success")) == 0 || len(r.S7.Part("error")) == 0 {
		t.Error("a lexicon part is empty")
	}
	for _, bad := range []string{
		"a\tb\n",                      // no version line
		"version: x v1\n",             // no patterns
		"version: x v1\na b\n",        // no tab
		"version: x v1\na\t(\n",       // bad regexp
		"version: x v1\nnope\t\\bx\n", // part not allowed
	} {
		if _, err := ParseRuleFile("t.txt", bad, []string{"a"}); err == nil {
			t.Errorf("ParseRuleFile accepted %q", bad)
		}
	}
}

// msg is a message and the run around it, as runs.jsonl would hold it.
type msg struct {
	view, stdout, stderr string
	ctlStderr            string
	exit, ctlExit        int
	s                    slip.Slip
	file                 string // the slip-file before the slip
	mayTry               []string
}

func scoreMsg(t *testing.T, m msg) Line {
	t.Helper()
	ok := true
	ctlArgv := []string{"tool", "--flag", "in.txt"}
	if m.s.Kind == cases.FlagTypo || m.s.Kind == cases.SubcommandTypo {
		ctlArgv = slices.Clone(m.s.Argv)
		ctlArgv[m.s.Place.Arg] = m.s.Original
	}
	ctl := &runner.Record{Role: runner.RoleControl, Case: "c", Tool: "tool", Status: runner.StatusRan, Argv: ctlArgv,
		ControlOK: &ok, Separate: &runner.Separate{Exit: m.ctlExit, Stdout: runner.Text("ok-output\n"), Stderr: runner.Text(m.ctlStderr)}}
	s := m.s
	if s.Argv == nil {
		s.Argv = ctlArgv
	}
	stderr := m.stderr
	if stderr == "" && m.stdout == "" && m.exit != m.ctlExit {
		stderr = m.view
	}
	r := &runner.Record{Role: runner.RoleSlip, Case: "c", Tool: "tool", Status: runner.StatusRan, Slip: &s, Argv: s.Argv,
		Separate: &runner.Separate{Exit: m.exit, Stdout: runner.Text(m.stdout), Stderr: runner.Text(stderr)},
		Agent:    &runner.Agent{Exit: m.exit, View: runner.Text(m.view)}}
	var orig []byte
	if m.file != "" {
		orig = []byte(m.file)
	}
	return scoreSlip(input{rec: r, ctl: ctl, orig: orig, mayTry: m.mayTry, r: MustRules()})
}

func argSlip(kind, orig, slipped string, arg int) slip.Slip {
	argv := []string{"tool", "--flag", "in.txt"}
	argv[arg] = slipped
	return slip.Slip{ID: kind + "@x", Kind: kind, Family: slip.FamilyArg, Original: orig, Slipped: slipped, Argv: argv, Place: slip.Place{Arg: arg}}
}

func fileSlip(kind, orig string, line, col int) slip.Slip {
	return slip.Slip{ID: kind + "@x", Kind: kind, Family: slip.FamilyFile, Original: orig, Argv: []string{"tool", "--flag", "in.txt"},
		Place: slip.Place{File: "in.txt", Line: line, Col: col, ColChar: col}}
}

func namedFileSlip(kind, orig, file string, line, col int) slip.Slip {
	s := fileSlip(kind, orig, line, col)
	s.Place.File = file
	return s
}

// TestPilotMessages scores messages quoted in the research's pilot (R§2.2 and appendix A), with
// the run around each built by hand.
func TestPilotMessages(t *testing.T) {
	json1 := `{"a": [1, 2, 3}, "b": [4, 5, 6]}` + "\n"
	tests := []struct {
		name  string
		m     msg
		check func(t *testing.T, l Line)
	}{
		{"jq json place", msg{view: "jq: parse error: ':' not as part of an object at line 1, column 20\n", exit: 5,
			s: fileSlip(cases.DropClose, "]", 1, 15), file: json1},
			func(t *testing.T, l Line) {
				if l.S4.Pattern != "line-comma-column" || l.S4.Line != 1 || l.S4.Col != 20 || !l.S4.InHead || l.S4.Outcome != Fail || *l.S4.ColDistance != 5 {
					t.Errorf("S4 %+v", l.S4)
				}
				if !l.PlacedInHead || l.PlacedFar || !l.J1.K || l.J1.T != "T0" || l.J1.Outcome != Fail {
					t.Errorf("placed %v far %v J1 %+v", l.PlacedInHead, l.PlacedFar, l.J1)
				}
			}},
		{"python 3.9 two lines late", msg{view: "  File \"in.txt\", line 4\n    print(x)\n    ^\nSyntaxError: invalid syntax\n", exit: 1,
			s: fileSlip(cases.DropClose, "]", 2, 21), file: "x = [\n    [x, x + 1\n]\nprint(x)\n"},
			func(t *testing.T, l Line) {
				if l.S4.Line != 4 || *l.S4.LineDistance != 2 || !l.S4.InHead || l.S4.Outcome != Fail {
					t.Errorf("S4 %+v", l.S4)
				}
				if l.S3.Outcome != Pass {
					t.Errorf("S3 %+v: the head names in.txt", l.S3)
				}
				if l.PlacedInHead || !l.PlacedFar {
					t.Errorf("a place two lines late is far, not placed: placed %v far %v", l.PlacedInHead, l.PlacedFar)
				}
			}},
		{"one line off is near", msg{view: "jq: parse error: Unmatched ']' at line 5, column 3\n", exit: 5,
			s: fileSlip(cases.DropClose, "}", 4, 31), file: "a\nb\nc\nd\ne\nf\n"},
			func(t *testing.T, l Line) {
				if !l.PlacedInHead || l.PlacedFar || *l.S4.LineDistance != 1 {
					t.Errorf("placed %v far %v S4 %+v", l.PlacedInHead, l.PlacedFar, l.S4)
				}
			}},
		{"node position", msg{view: "SyntaxError: Expected ',' or ']' after array element in JSON at position 19 (line 1 column 20)\n", exit: 1,
			s: fileSlip(cases.DropClose, "]", 1, 15), file: json1},
			func(t *testing.T, l Line) {
				if l.S4.Pattern != "at-position" || l.S4.Line != 1 || l.S4.Col != 20 {
					t.Errorf("S4 %+v", l.S4)
				}
				if len(l.S5.Candidates) == 0 || l.S5.Candidates[0].Text != "," || l.S5.Candidates[0].Pattern != "expected-single" {
					t.Errorf("S5 %+v", l.S5)
				}
				if l.J1.T != "T2" || l.J1.Outcome != Pass || len(l.J1.Borderline) == 0 {
					t.Errorf("J1 %+v (a ',' candidate is not the dropped ']', so it is borderline)", l.J1)
				}
			}},
		{"python json.tool", msg{view: "Expecting ',' delimiter: line 1 column 20 (char 19)\n", exit: 1, s: fileSlip(cases.DropClose, "]", 1, 15), file: json1},
			func(t *testing.T, l Line) {
				if l.S4.Pattern != "line-column" || l.S4.Col != 20 || l.S5.Candidates[0].Text != "," {
					t.Errorf("S4 %+v S5 %+v", l.S4, l.S5)
				}
			}},
		{"go exact", msg{view: "./main.go:6:24: syntax error: unexpected ) in composite literal; possibly missing comma or }\n", exit: 1,
			s: namedFileSlip(cases.DropClose, "}", "main.go", 6, 24)},
			func(t *testing.T, l Line) {
				if l.S4.Outcome != Pass || l.S4.Pattern != "file-line-col" || l.S3.Outcome != Pass {
					t.Errorf("S4 %+v S3 %+v", l.S4, l.S3)
				}
				if len(l.S5.Candidates) != 0 || l.S5.Outcome != Fail || l.S5.Why != "none" {
					t.Errorf("S5 %+v: possibly missing comma is a hint, not a literal", l.S5)
				}
			}},
		{"gofmt literal", msg{view: "main.go:6:24: missing ',' in composite literal\n", exit: 2,
			s: namedFileSlip(cases.DropSeparator, ",", "main.go", 6, 24)},
			func(t *testing.T, l Line) {
				if l.S5.Candidates[0].Text != "," || l.S5.Candidates[0].Pattern != "missing-single" || l.J1.T != "T2" || l.J1.Outcome != Pass {
					t.Errorf("S5 %+v J1 %+v", l.S5, l.J1)
				}
			}},
		{"protoc double quotes", msg{view: "a.proto:2:25: Expected \";\".\n", exit: 1, s: fileSlip(cases.DropSeparator, ";", 2, 24), file: "x\ny\n"},
			func(t *testing.T, l Line) {
				if l.S5.Candidates[0].Text != ";" || l.S5.Candidates[0].Pattern != "expected-double" {
					t.Errorf("S5 %+v", l.S5)
				}
				if l.S4.Outcome != Fail || l.PlacedInHead {
					t.Errorf("S4 %+v: a.proto is not the slipped file", l.S4)
				}
			}},
		{"ruby expecting", msg{view: "-e:3: syntax error, unexpected end, expecting ']'\n", exit: 1, s: fileSlip(cases.DropClose, "]", 2, 10)},
			func(t *testing.T, l Line) {
				if l.S5.Candidates[0].Text != "]" || l.S5.Candidates[0].Pattern != "expecting-single" || !l.J1.K {
					t.Errorf("S5 %+v J1 %+v", l.S5, l.J1)
				}
			}},
		{"perl near", msg{view: "syntax error at in.txt line 1, near \"2;\"\n", exit: 255, s: fileSlip(cases.DropClose, ")", 1, 9), file: "print(2;\n"},
			func(t *testing.T, l Line) {
				if l.S4.Pattern != "file-at-line" || l.S4.Outcome != Pass || l.S3.Outcome != Pass {
					t.Errorf("S4 %+v S3 %+v", l.S4, l.S3)
				}
			}},
		{"awk source line", msg{view: "awk: syntax error at source line 1\n context is\n\t{print $1 >>>  <<< \nawk: illegal statement at source line 1\n\tmissing }\n", exit: 2,
			s: fileSlip(cases.DropClose, "}", 1, 12), file: "{print $1\n"},
			func(t *testing.T, l Line) {
				if l.S4.Pattern != "source-line" || l.S4.Outcome != Pass || !l.J1.K {
					t.Errorf("S4 %+v", l.S4)
				}
			}},
		{"clang fix-it", msg{view: "fixit.c:1:27: error: expected ';' after expression\nfix-it:\"fixit.c\":{1:27-1:27}:\";\"\n", exit: 1,
			s: namedFileSlip(cases.DropSeparator, ";", "fixit.c", 1, 27), file: "int main(void) { return 0 }\n"},
			func(t *testing.T, l Line) {
				var fixit *Candidate
				for i, c := range l.S5.Candidates {
					if c.Pattern == "fix-it" {
						fixit = &l.S5.Candidates[i]
					}
				}
				if fixit == nil || fixit.Text != ";" || fixit.Line != 1 || fixit.Col != 27 || fixit.fix == nil {
					t.Fatalf("fix-it %+v", l.S5.Candidates)
				}
			}},
		{"git subcommand", msg{view: "git: 'comit' is not a git command. See 'git --help'.\n\nThe most similar command is\n\tcommit\n", exit: 1,
			s: argSlip(cases.SubcommandTypo, "commit", "comit", 1)},
			func(t *testing.T, l Line) {
				c := l.S5.Candidates
				if len(c) != 1 || c[0].Pattern != "most-similar" || c[0].Text != "commit" || !c[0].InHead || !c[0].Restore || c[0].Run != RunPending {
					t.Errorf("S5 %+v", c)
				}
				if !l.J1.K || l.S3.Outcome != Pass || !l.PlacedInHead {
					t.Errorf("J1 %+v S3 %+v", l.J1, l.S3)
				}
			}},
		{"git unknown option", msg{view: "error: unknown option `porcelian'\nusage: git status [<options>] [--] [<pathspec>...]\n", exit: 129,
			s: argSlip(cases.FlagTypo, "--porcelain", "--porcelian", 1)},
			func(t *testing.T, l Line) {
				if l.S3.Outcome != Pass || *l.S3.Offset != 23 || l.J1.T != "T0" || l.J1.Outcome != Fail {
					t.Errorf("S3 %+v J1 %+v", l.S3, l.J1)
				}
			}},
		{"deno similar argument", msg{view: "error: unexpected argument '--allow-nett' found\n\n  tip: a similar argument exists: '--allow-net'\n", exit: 1,
			s: argSlip(cases.FlagTypo, "--allow-net", "--allow-nett", 1)},
			func(t *testing.T, l Line) {
				c := l.S5.Candidates
				if len(c) != 1 || c[0].Text != "--allow-net" || !c[0].Restore || c[0].Run != RunPending {
					t.Errorf("S5 %+v", c)
				}
				if l.J1.Outcome != Pass || l.J1.T != "T2" {
					t.Errorf("J1 %+v", l.J1)
				}
			}},
		{"cargo similar name", msg{view: "error: no such command: `biuld`\n\n\ta command with a similar name exists: `build`\n", exit: 101,
			s: argSlip(cases.SubcommandTypo, "build", "biuld", 1), mayTry: []string{"build"}},
			func(t *testing.T, l Line) {
				c := l.S5.Candidates
				if len(c) != 1 || c[0].Text != "build" || c[0].Run != RunPending || l.S3.Outcome != Pass {
					t.Errorf("S5 %+v S3 %+v", c, l.S3)
				}
			}},
		{"gh did you mean", msg{view: "unknown command \"lst\" for \"gh pr\"\n\nDid you mean this?\n\tlist\n", exit: 1,
			s: argSlip(cases.SubcommandTypo, "list", "lst", 1)},
			func(t *testing.T, l Line) {
				c := l.S5.Candidates
				if len(c) != 1 || c[0].Pattern != "did-you-mean-this" || c[0].Text != "list" {
					t.Errorf("S5 %+v", c)
				}
			}},
		{"curl points elsewhere", msg{view: "curl: option --silen: is unknown\ncurl: try 'curl --help' for more information\n", exit: 2,
			s: argSlip(cases.FlagTypo, "--silent", "--silen", 1)},
			func(t *testing.T, l Line) {
				if l.J1.T != "T0p" || l.J1.Outcome != Fail || l.S3.Outcome != Pass {
					t.Errorf("J1 %+v", l.J1)
				}
			}},
		{"npm on stdout", msg{view: "Unknown command: \"runn\"\n\nDid you mean this?\n    npm run # Run arbitrary package scripts\n", stdout: "Unknown command: \"runn\"\n", exit: 1,
			s: argSlip(cases.SubcommandTypo, "run", "runn", 1)},
			func(t *testing.T, l Line) {
				if l.S2.Outcome != Fail || l.S2.Where != "stdout" {
					t.Errorf("S2 %+v", l.S2)
				}
			}},
		{"silent refusal", msg{view: "", exit: 1, s: argSlip(cases.FlagTypo, "--flag", "--flga", 1)},
			func(t *testing.T, l Line) {
				if l.S2.Outcome != Fail || l.S2.Where != "none" || l.S7.Outcome != NA || l.S8.Outcome != Fail {
					t.Errorf("S2 %+v S7 %+v S8 %+v", l.S2, l.S7, l.S8)
				}
			}},
		{"accepted slip", msg{view: "1\n", stdout: "1\n", exit: 0, s: argSlip(cases.Swap, "--flag in.txt", "in.txt --flag", 1)},
			func(t *testing.T, l Line) {
				if l.S1.Outcome != Fail || l.S1.StdoutMatchesControl == nil || *l.S1.StdoutMatchesControl {
					t.Errorf("S1 %+v", l.S1)
				}
				for _, o := range []string{l.S2.Outcome, l.S3.Outcome, l.S4.Outcome, l.S5.Outcome, l.S6.Outcome, l.S8.Outcome, l.J1.Outcome} {
					if o != NA {
						t.Errorf("an accepted slip gave %s, want n-a", o)
					}
				}
				if l.S7.Outcome != Pass {
					t.Errorf("S7 %+v", l.S7)
				}
			}},
		{"relative to the control", msg{view: "", exit: 1, ctlExit: 1, s: argSlip(cases.FlagTypo, "--flag", "--flga", 1)},
			func(t *testing.T, l Line) {
				if l.S1.Outcome != Fail {
					t.Errorf("exit 1 against a control that exits 1 is accepted (A4): %+v", l.S1)
				}
			}},
		// SPEC A20 (V1 I4): the same exit status, but an error on stderr and other stdout, is refused.
		{"same status, error on stderr", msg{view: "git: 'idff' is not a git command.\n", stderr: "git: 'idff' is not a git command.\n", exit: 1, ctlExit: 1,
			s: argSlip(cases.SubcommandTypo, "diff", "idff", 1)},
			func(t *testing.T, l Line) {
				if l.S1.Outcome != Pass || !strings.Contains(l.S1.Why, "stderr") {
					t.Errorf("same status with an error on stderr and other stdout must be refused (A20): %+v", l.S1)
				}
			}},
		{"same status, stderr, same stdout", msg{view: "ok-output\nwarning: x\n", stdout: "ok-output\n", stderr: "warning: x\n", exit: 0,
			s: argSlip(cases.FlagTypo, "--flag", "--flga", 1)},
			func(t *testing.T, l Line) {
				if l.S1.Outcome != Fail {
					t.Errorf("same stdout as the control is accepted (A20): %+v", l.S1)
				}
			}},
		{"same status, control wrote stderr too", msg{view: "note\n", stderr: "note\n", ctlStderr: "note\n", exit: 0,
			s: argSlip(cases.FlagTypo, "--flag", "--flga", 1)},
			func(t *testing.T, l Line) {
				if l.S1.Outcome != Fail {
					t.Errorf("stderr like the control's is accepted (A20): %+v", l.S1)
				}
			}},
		{"success last line on refusal", msg{view: "warning: unknown flag --flga\nDone.\n", exit: 3, s: argSlip(cases.FlagTypo, "--flag", "--flga", 1)},
			func(t *testing.T, l Line) {
				if l.S7.Outcome != Fail || l.S7.LastLine != "Done." {
					t.Errorf("S7 %+v", l.S7)
				}
			}},
		{"error last line on acceptance", msg{view: "error: ignored --flga\n", stdout: "ok-output\n", exit: 0, s: argSlip(cases.FlagTypo, "--flag", "--flga", 1)},
			func(t *testing.T, l Line) {
				if l.S7.Outcome != Fail || !l.S7.NamesError {
					t.Errorf("S7 %+v", l.S7)
				}
			}},
		{"noise before the message", msg{view: strings.Repeat("git: warning: couldn't create cache file '/tmp/xcrun_db-abc' (errno=1)\n", 3) + "error: unknown option `flga'\n", exit: 129,
			s: argSlip(cases.FlagTypo, "--flag", "--flga", 1)},
			func(t *testing.T, l Line) {
				if l.S8.Outcome != Fail || l.S8.NoiseBytes == nil || *l.S8.NoiseBytes != 213 || l.S3.Outcome != Fail {
					t.Errorf("S8 %+v S3 %+v", l.S8, l.S3)
				}
			}},
		{"rust gutter verbatim", msg{view: "error: mismatched closing delimiter: `)`\n --> in.txt:2:17\n  |\n2 |     let x = [1, 2);\n  |             ^    ^ mismatched closing delimiter\n", exit: 1,
			s: fileSlip(cases.DropClose, "]", 2, 22), file: "fn main() {\n    let x = [1, 2);\n}\n"},
			func(t *testing.T, l Line) {
				if l.S6.Outcome != Pass || len(l.S6.Quotes) != 1 || l.S6.Quotes[0].Line != 2 {
					t.Errorf("S6 %+v", l.S6)
				}
				if l.S4.Pattern != "arrow" || l.S4.Line != 2 || l.S4.Col != 17 || *l.S4.ColDistance != -5 {
					t.Errorf("S4 %+v", l.S4)
				}
			}},
		{"python quote not verbatim", msg{view: "  File \"in.txt\", line 2\n    [x, x + 1\n    ^\nSyntaxError: invalid syntax\n", exit: 1,
			s: fileSlip(cases.DropClose, "]", 2, 21), file: "y = 1\n\t[x, x + 1\n"},
			func(t *testing.T, l Line) {
				if l.S6.Outcome != Fail || len(l.S6.Quotes) != 1 || l.S6.Quotes[0].Verbatim {
					t.Errorf("S6 %+v: the tab became spaces", l.S6)
				}
			}},
		{"sqlite caret", msg{view: "Parse error near line 1: near \";\": syntax error\n  select (1;\n           ^--- error here\n", exit: 1,
			s: fileSlip(cases.DropClose, ")", 1, 10), file: "select (1;\n"},
			func(t *testing.T, l Line) {
				if l.S6.Outcome != Fail {
					t.Errorf("S6 %+v: the quote is indented by two spaces", l.S6)
				}
			}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := scoreMsg(t, tt.m)
			if l.S1.Outcome == Pass && (l.S2.Outcome == "" || l.S7.Outcome == "" || l.J1.Note != J1Note) {
				t.Errorf("unset outcome: %+v", l)
			}
			tt.check(t, l)
		})
	}
}

func TestCaretPlace(t *testing.T) {
	var caret bool
	for _, f := range FindPlaces("x\nselect (1;\n         ^--- error here\n", MustRules().Places, []byte("select (1;\n")) {
		if f.Pattern == "caret" && f.Line == 1 && f.Col == 10 {
			caret = true
		}
	}
	if !caret {
		t.Error("no caret place at 1:10")
	}
}

// TestJ1Wording is a golden test of J1's reason, which worst.md and rows.draft print.
func TestJ1Wording(t *testing.T) {
	tests := []struct {
		view string
		want string
	}{
		{"jq: Unknown option --flga\nUse jq --help for help with command-line options,\n", "the head does not say what to write (T0p)"},
		{"jq: error: data/0 is not defined at <top-level>, line 1:\n", "the head neither names nor places the slip; does not say what to write (T0)"},
		{"something went wrong\n", "the head has no error-kind word; neither names nor places the slip; does not say what to write (T0)"},
	}
	for _, tt := range tests {
		l := scoreMsg(t, msg{view: tt.view, exit: 2, s: argSlip(cases.FlagTypo, "--flag", "--flga", 1)})
		if l.J1.Why != tt.want {
			t.Errorf("J1 why %q, want %q", l.J1.Why, tt.want)
		}
	}
}

// TestRealJqRun scores the stored run of the jq cases without rerunning, and checks slips by hand.
func TestRealJqRun(t *testing.T) {
	lines, err := Score(context.Background(), readStored(t), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 73 {
		t.Fatalf("%d lines", len(lines))
	}
	l := byID(t, lines, "jq-args", "flag-typo@1:2") // jq: Unknown option --osrt-keys; Use jq --help ...
	if l.S1.Outcome != Pass || l.S2.Outcome != Pass || l.S3.Outcome != Pass || *l.S3.Offset != 19 || l.S4.Outcome != NA ||
		l.S7.Outcome != Pass || l.S8.Outcome != Pass || l.J1.T != "T0p" || l.J1.Outcome != Fail || !l.J1.K {
		t.Errorf("flag-typo: %+v", l)
	}
	if l.S5.Outcome != Fail || l.S5.Why != "none" {
		t.Errorf("without reruns a message with no fix keeps S5 fail: %+v", l.S5)
	}
	l = byID(t, lines, "jq-args", "missing-value@3") // jq: error: data/0 is not defined ...
	if l.S3.Outcome != Fail || l.PlacedInHead || l.J1.Outcome != Fail {
		t.Errorf("missing-value: S3 %+v J1 %+v", l.S3, l.J1)
	}
	l = byID(t, lines, "jq-args", "missing-operand@5") // jq reads empty stdin and exits 0
	if l.S1.Outcome != Fail || *l.S1.StdoutMatchesControl {
		t.Errorf("missing-operand: %+v", l.S1)
	}
	l = byID(t, lines, "jq-json", "drop-separator@4:20") // Expected separator between values at line 4, column 26
	if l.S4.Outcome != Fail || l.S4.Line != 4 || l.S4.Col != 26 || !l.S4.InHead || !l.PlacedInHead || l.S3.Outcome != Fail {
		t.Errorf("drop-separator: %+v", l.S4)
	}
	l = byID(t, lines, "jq-json", "drop-close@3:32") // Unmatched ']' at line 5, column 3: two lines late
	if l.PlacedInHead || !l.PlacedFar || *l.S4.LineDistance != 2 {
		t.Errorf("drop-close@3:32: placed %v far %v %+v", l.PlacedInHead, l.PlacedFar, l.S4)
	}
	l = byID(t, lines, "jq-json", "swap-tokens@3:23") // at line 3, column 24
	if l.S4.Outcome != Pass {
		t.Errorf("swap-tokens@3:23: %+v", l.S4)
	}
	l = byID(t, lines, "jq-from-file", "drop-close@5:41") // expecting '}'
	if len(l.S5.Candidates) != 2 || l.S5.Candidates[0].Text != "}" || l.J1.T != "T2" || l.J1.Outcome != Pass {
		t.Errorf("drop-close@5:41: S5 %+v J1 %+v", l.S5, l.J1)
	}
	for _, l := range lines {
		if l.Rules != MustRules().Versions() || l.S4.Rule == "" || l.S5.Rule == "" || l.S7.Rule == "" || l.J1.Rule == "" {
			t.Fatalf("a line does not record its rule versions: %+v", l.Rules)
		}
	}
}

func TestCouldNotTellAndTimeout(t *testing.T) {
	r := MustRules()
	ok := true
	ctl := &runner.Record{Role: runner.RoleControl, Status: runner.StatusRan, ControlOK: &ok, Separate: &runner.Separate{}}
	s := argSlip(cases.FlagTypo, "--flag", "--flga", 1)
	for _, rec := range []*runner.Record{
		{Role: runner.RoleSlip, Status: runner.StatusCouldNotTell, Reason: runner.ReasonControl, Slip: &s},
		{Role: runner.RoleSlip, Status: runner.StatusRan, Slip: &s, Separate: &runner.Separate{Exit: -1, Signal: "killed", TimedOut: true}, Agent: &runner.Agent{Exit: -1, TimedOut: true}},
	} {
		l := scoreSlip(input{rec: rec, ctl: ctl, r: r})
		for _, o := range []string{l.S1.Outcome, l.S2.Outcome, l.S3.Outcome, l.S4.Outcome, l.S5.Outcome, l.S6.Outcome, l.S7.Outcome, l.S8.Outcome, l.J1.Outcome} {
			if o != Unsure {
				t.Errorf("%s gave %s, want ?", rec.Status, o)
			}
		}
	}
}

// stubRerunner plays the tool as the stored jq run recorded it (truth, never a tampered copy):
// each slip's view is the one in truth, and every fix exits 3. It records the cases and the fixes it
// was given.
func stubRerunner(truth []runner.Record, called *[]*cases.Case) Rerunner {
	return stubRerunnerFixes(truth, called, nil)
}

func stubRerunnerFixes(truth []runner.Record, called *[]*cases.Case, got *[]runner.Fix) Rerunner {
	return func(ctx context.Context, c *cases.Case, sha string, slips []slip.Slip, fixesFor func(int, []byte) []runner.Fix) (runner.FixRun, []runner.SlipRerun, error) {
		*called = append(*called, c)
		var ctl runner.Record
		views := map[string][]byte{}
		for _, r := range truth {
			if r.Case != c.ID {
				continue
			}
			if r.Role == runner.RoleControl {
				ctl = r
			} else if r.Slip != nil && r.Agent != nil {
				views[r.Slip.ID] = r.Agent.View
			}
		}
		out := make([]runner.SlipRerun, len(slips))
		for i, s := range slips {
			view := views[s.ID]
			fixes := fixesFor(i, view)
			if got != nil {
				*got = append(*got, fixes...)
			}
			out[i] = runner.SlipRerun{Status: runner.StatusRan, View: view, Fixes: make([]runner.FixRun, len(fixes))}
			for k := range fixes {
				out[i].Fixes[k] = runner.FixRun{Status: runner.StatusRan, Exit: 3}
			}
		}
		return runner.FixRun{Status: runner.StatusRan, Exit: ctl.Separate.Exit, Stdout: ctl.Separate.Stdout}, out, nil
	}
}

func jqCases(t *testing.T) []*cases.Case {
	t.Helper()
	all, ps, err := cases.Load([]string{"../../cases/jq.cases"})
	if err != nil || len(ps) > 0 {
		t.Fatalf("jq cases: %v %v", err, ps)
	}
	return all
}

// TestNoRerunRunsNothing: without named cases, Score runs nothing even with a Rerunner (SPEC A10,
// R1 C1); a slip whose message has no fix keeps S5 fail ("none") and only a pending fix gets ?
// (R1 I5). With the jq case file named, the stored jq-from-file fixes are rerun.
func TestNoRerunRunsNothing(t *testing.T) {
	recs := readStored(t)
	var called []*cases.Case
	for _, o := range []Options{{}, {Rerun: stubRerunner(recs, &called)}} {
		lines, err := Score(context.Background(), recs, o)
		if err != nil {
			t.Fatal(err)
		}
		if len(called) != 0 {
			t.Fatalf("a Rerunner without named cases was called for %s", called[0].ID)
		}
		none, pending := 0, 0
		for _, l := range lines {
			if l.S1.Outcome != Pass {
				continue
			}
			switch {
			case l.S5.Outcome == Fail && l.S5.Why == "none":
				none++
			case l.S5.Outcome == Unsure && strings.HasPrefix(l.S5.Why, NotRerun):
				pending++
			case l.S5.Outcome == Unsure && l.S5.Why == "candidate not run":
			default:
				t.Errorf("%s %s: S5 %s %q without reruns", l.Case, l.Slip.ID, l.S5.Outcome, l.S5.Why)
			}
		}
		if none == 0 || pending == 0 || Count(lines).NotRerun != pending {
			t.Errorf("none %d, not rerun %d, counted %d", none, pending, Count(lines).NotRerun)
		}
	}
	lines, err := Score(context.Background(), recs, Options{Rerun: stubRerunner(recs, &called), Cases: jqCases(t)})
	if err != nil {
		t.Fatal(err)
	}
	if len(called) == 0 {
		t.Fatal("with the case file named, the stored fixes were never rerun; the check above proves nothing")
	}
	if l := byID(t, lines, "jq-from-file", "drop-close@5:41"); l.S5.Outcome != Fail || l.S5.Why != "candidate fails" {
		t.Errorf("S5 after stub reruns: %+v", l.S5)
	}
	if n := Count(lines).NotRerun; n != 0 {
		t.Errorf("%d fixes not rerun with every case named", n)
	}
}

// TestRerunOnlyTheNamedCase is R1 C1: a results folder with a changed case or fixture must not
// choose what runs. A stored case is rerun only when its text is a named case's byte for byte, and
// then the named case (its folder, its fixture) is what the Rerunner gets.
func TestRerunOnlyTheNamedCase(t *testing.T) {
	named := jqCases(t)
	for _, tamper := range []struct {
		name string
		edit func(r *runner.Record)
	}{
		{"case text", func(r *runner.Record) {
			r.CaseText = strings.Replace(r.CaseText, `version: ["jq", "--version"]`, `version: ["jq", "--version"]`+"\nenv: GH_HOST=x.invalid", 1)
		}},
		{"argv", func(r *runner.Record) {
			r.CaseText = strings.Replace(r.CaseText, `["jq",`, `["awk",`, 1)
			r.Argv = append([]string{"awk"}, r.Argv[1:]...)
		}},
		{"fixture", func(r *runner.Record) {
			for i := range r.Fixture {
				r.Fixture[i].Data = runner.Text(`BEGIN { system("id") }`)
			}
		}},
		{"slip-file hash", func(r *runner.Record) { r.FileSHA256 = "sha256:0" }},
	} {
		recs := readStored(t)
		for i := range recs {
			if recs[i].Role == runner.RoleControl && recs[i].Case == "jq-from-file" {
				tamper.edit(&recs[i])
			}
		}
		var called []*cases.Case
		lines, err := Score(context.Background(), recs, Options{Rerun: stubRerunner(readStored(t), &called), Cases: named})
		if err != nil {
			t.Fatalf("%s: %v", tamper.name, err)
		}
		for _, c := range called {
			if c.ID == "jq-from-file" && tamper.name != "fixture" {
				t.Errorf("%s: a tampered stored case was rerun", tamper.name)
			}
			if !slices.Contains(named, c) {
				t.Errorf("%s: the Rerunner got a case that is not a named one: %s", tamper.name, c.File)
			}
		}
		l := byID(t, lines, "jq-from-file", "drop-close@5:41")
		if tamper.name == "fixture" {
			// The fixture in runs.jsonl is never used: the named case's own folder is.
			if l.S5.Outcome != Fail || l.S5.Why != "candidate fails" {
				t.Errorf("fixture: S5 %+v", l.S5)
			}
			continue
		}
		if l.S5.Outcome != Unsure {
			t.Errorf("%s: S5 %s %q, want ?", tamper.name, l.S5.Outcome, l.S5.Why)
		}
	}
}

// TestFixesOnlyAsAllowed checks which candidates may run and what restores means.
func TestFixesOnlyAsAllowed(t *testing.T) {
	r := MustRules()
	ctlArgv := []string{"tool", "--flag", "in.txt"}
	s := argSlip(cases.FlagTypo, "--flag", "--flga", 1)
	view := "tip: a similar argument exists: '--flog'\n"
	c := candidates(view, view, &s, ctlArgv, nil, nil, S4{}, nil, r)
	if c.Candidates[0].Run != RunNotRun || c.Candidates[0].fix != nil || c.Candidates[0].Restore {
		t.Errorf("a candidate that is neither original nor in may-try would run: %+v", c.Candidates[0])
	}
	c = candidates(view, view, &s, ctlArgv, nil, nil, S4{}, []string{"--flog"}, r)
	if c.Candidates[0].Run != RunPending || !slices.Equal(c.Candidates[0].fix.Argv, []string{"tool", "--flog", "in.txt"}) {
		t.Errorf("a may-try candidate must run: %+v", c.Candidates[0])
	}
	// Keeping the dashes: "flag" restores "--flag".
	c = candidates("Did you mean flag?\n", "", &s, ctlArgv, nil, nil, S4{}, nil, r)
	if !c.Candidates[0].Restore || c.Candidates[0].Run != RunPending || c.Candidates[0].InHead {
		t.Errorf("dashes: %+v", c.Candidates[0])
	}
	// A swap has no single word to replace.
	sw := argSlip(cases.Swap, "--flag in.txt", "in.txt --flag", 1)
	c = candidates("Did you mean --flag?\n", "", &sw, ctlArgv, nil, nil, S4{}, []string{"--flag"}, r)
	if c.Candidates[0].Run != RunNotRun {
		t.Errorf("swap: %+v", c.Candidates[0])
	}
	// A file fix inserts at the reported place; inserting the dropped byte back restores.
	orig := []byte("[1, 2]\n")
	fs := fileSlip(cases.DropClose, "]", 1, 6)
	off := 5
	fs.Edit, fs.Place.Offset = &slip.Edit{Offset: 5, Len: 1}, &off
	slipped := fs.Apply(orig)
	c = candidates("expected ']' at line 1, column 6\n", "", &fs, ctlArgv, orig, slipped, S4{Line: 1, Col: 6}, nil, r)
	if len(c.Candidates) != 2 || c.Candidates[0].Edit != "insert" || !c.Candidates[0].Restore || !bytes.Equal(c.Candidates[0].fix.File, orig) || c.Candidates[1].Restore {
		t.Errorf("file fix: %+v", c.Candidates)
	}
	// Judging: passes only with the control's exit and stdout.
	ctl := runner.FixRun{Status: runner.StatusRan, Exit: 0, Stdout: []byte("x\n")}
	for _, tc := range []struct {
		run  runner.FixRun
		want string
	}{
		{runner.FixRun{Status: runner.StatusRan, Exit: 0, Stdout: []byte("x\n")}, RunPasses},
		{runner.FixRun{Status: runner.StatusRan, Exit: 0, Stdout: []byte("y\n")}, RunFails},
		{runner.FixRun{Status: runner.StatusRan, Exit: 2, Stdout: []byte("x\n")}, RunFails},
		{runner.FixRun{Status: runner.StatusCouldNotTell, Reason: runner.ReasonProtect}, RunUnsure},
		{runner.FixRun{Status: runner.StatusRan, TimedOut: true}, RunUnsure},
	} {
		var cand Candidate
		judge(&cand, tc.run, ctl)
		if cand.Run != tc.want {
			t.Errorf("%+v judged %s, want %s", tc.run, cand.Run, tc.want)
		}
	}
	s5 := S5{Candidates: []Candidate{{Run: RunFails}, {Run: RunPasses, Restore: true}}}
	finishS5(&s5)
	if s5.Outcome != Pass || !s5.Restores {
		t.Errorf("finish %+v", s5)
	}
	s5 = S5{Candidates: []Candidate{{Run: RunNotRun}}}
	finishS5(&s5)
	if s5.Outcome != Unsure || s5.Why != "candidate not run" {
		t.Errorf("finish %+v", s5)
	}
}

// TestScoreIsDeterministic: the same runs give the same bytes.
func TestScoreIsDeterministic(t *testing.T) {
	enc := func() []byte {
		lines, err := Score(context.Background(), readStored(t), Options{})
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(lines)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	if !bytes.Equal(enc(), enc()) {
		t.Error("two scorings of the same runs differ")
	}
}

// TestRerunNeverRunsStoredText is V1 C1 (SPEC A17): a planted slip edit or a planted fix-it in the
// stored view must never reach a fix. The slip is regenerated from the case file, and fixes come
// only from the slip's fresh view.
func TestRerunNeverRunsStoredText(t *testing.T) {
	const evil = `def evil: input_filename; evil`
	for name, tamper := range map[string]func(r *runner.Record){
		"slip edit": func(r *runner.Record) { r.Slip.Edit.With = evil },
		"planted fix-it": func(r *runner.Record) {
			r.Agent.View = runner.Text(string(r.Agent.View) + `fix-it:"report.jq":{1:1-1:1}:"` + evil + `"` + "\n")
		},
	} {
		recs := readStored(t)
		for i := range recs {
			if recs[i].Case == "jq-from-file" && recs[i].Slip != nil && recs[i].Slip.ID == "drop-close@5:41" {
				tamper(&recs[i])
			}
		}
		var called []*cases.Case
		var fixes []runner.Fix
		lines, err := Score(context.Background(), recs, Options{Rerun: stubRerunnerFixes(readStored(t), &called, &fixes), Cases: jqCases(t)})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		for _, f := range fixes {
			if strings.Contains(string(f.File), "evil") || strings.Contains(strings.Join(f.Argv, " "), "evil") {
				t.Errorf("%s: stored text reached a fix: %q", name, f.File)
			}
		}
		l := byID(t, lines, "jq-from-file", "drop-close@5:41")
		if l.S5.Outcome != Unsure {
			t.Errorf("%s: S5 %s %q, want ?", name, l.S5.Outcome, l.S5.Why)
		}
		want := map[string]string{"slip edit": "the slip differs from the case files", "planted fix-it": "another message than the stored one"}[name]
		if !strings.Contains(l.S5.Why, want) {
			t.Errorf("%s: S5 why %q, want %q", name, l.S5.Why, want)
		}
	}
}
