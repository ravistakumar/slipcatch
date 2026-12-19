package runner

import (
	"context"
	"strings"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/cases"
	"github.com/ravistakumar/slipcatch/internal/slip"
)

func TestCheckFixRefuses(t *testing.T) {
	c := tcase(t, []string{"cat", "--flag", "d.json"}, map[string]string{"d.json": "[1]\n"})
	c.SlipFile = "d.json"
	c.Protect = []string{"d.json"}
	ok := []Fix{
		{Argv: []string{"cat", "--flog", "d.json"}},
		{Argv: []string{"cat", "--flag", "d.json"}, File: []byte("[1]\n")},
	}
	for _, f := range ok {
		if err := CheckFix(c, f); err != nil {
			t.Errorf("%v refused: %v", f.Argv, err)
		}
	}
	for _, f := range []Fix{
		{Argv: []string{"sh", "--flag", "d.json"}},                         // the program
		{Argv: []string{"cat", "--flog", "e.json"}},                        // two tokens
		{Argv: []string{"cat", "--flag", "e.json"}},                        // a protected token
		{Argv: []string{"cat", "--flag"}},                                  // length
		{Argv: []string{"cat", "--flog", "d.json"}, File: []byte("[1]\n")}, // file fix that changes argv
		{Argv: []string{"cat", "--flag", "/"}},                             // protected, and a root path
	} {
		if err := CheckFix(c, f); err == nil {
			t.Errorf("%v was allowed", f.Argv)
		}
	}
	c.SlipFile = ""
	if err := CheckFix(c, Fix{Argv: c.Argv, File: []byte("x")}); err == nil {
		t.Error("a file fix was allowed for a case with no slip-file")
	}
}

func TestRerunRunsFixesAgainstAFreshControl(t *testing.T) {
	c := tcase(t, []string{"cat", "d.json"}, map[string]string{"d.json": "[1, 2]\n"})
	c.SlipFile = "d.json"
	c.Slips = []string{cases.DropClose}
	o := topts(t)
	var base Record
	so := o
	so.defaults()
	if _, reason, detail := setup(context.Background(), c, so, &base); reason != "" {
		t.Fatalf("setup: %s %s", reason, detail)
	}
	slips := slip.Enumerate(c, []byte("[1, 2]\n"))
	if len(slips) != 1 {
		t.Fatalf("%d slips", len(slips))
	}
	var seen []byte
	fixes := []Fix{
		{Argv: c.Argv, File: []byte("[1, 2]\n")},
		{Argv: c.Argv, File: []byte("[1, 3]\n")},
		{Argv: []string{"cat", "missing.json"}},
		{Argv: []string{"rm", "d.json"}},
	}
	ctl, out, err := Rerun(context.Background(), c, base.ToolSHA256, slips, func(i int, view []byte) []Fix {
		seen = view
		return fixes
	}, o)
	if err != nil {
		t.Fatal(err)
	}
	if ctl.Status != StatusRan || ctl.Exit != 0 || string(ctl.Stdout) != "[1, 2]\n" {
		t.Fatalf("control %+v", ctl)
	}
	// The fixes are built from the slip's fresh run: cat printed the slipped file.
	if out[0].Status != StatusRan || string(seen) != "[1, 2\n" || string(out[0].View) != "[1, 2\n" {
		t.Fatalf("slip rerun %+v, view %q", out[0], seen)
	}
	runs := out[0].Fixes
	if runs[0].Exit != 0 || string(runs[0].Stdout) != "[1, 2]\n" {
		t.Errorf("restoring fix %+v", runs[0])
	}
	if string(runs[1].Stdout) != "[1, 3]\n" {
		t.Errorf("the fix's file was not used: %+v", runs[1])
	}
	if runs[2].Status != StatusRan || runs[2].Exit == 0 {
		t.Errorf("argument fix %+v", runs[2])
	}
	if runs[3].Status != StatusCouldNotTell || runs[3].Reason != ReasonProtect {
		t.Errorf("a never-run fix ran: %+v", runs[3])
	}
	if n := len(entries(t, o.TempDir)); n != 0 {
		t.Errorf("%d roots were left behind", n)
	}

	never := func(int, []byte) []Fix { t.Error("fixesFor called"); return nil }
	// A different binary: nothing runs.
	_, out, _ = Rerun(context.Background(), c, "sha256:other", slips, never, o)
	if out[0].Status != StatusCouldNotTell || out[0].Reason != ReasonSetup || !strings.Contains(out[0].Detail, "binary changed") {
		t.Errorf("tool SHA mismatch: %+v", out[0])
	}

	// A control that fails now: every slip could not tell.
	bad := tcase(t, []string{"cat", "gone.json"}, map[string]string{"d.json": "x\n"})
	bad.SlipFile = "d.json"
	ctl, out, _ = Rerun(context.Background(), bad, base.ToolSHA256, slips, never, o)
	if ctl.Status != StatusCouldNotTell || out[0].Status != StatusCouldNotTell || out[0].Reason != ReasonControl {
		t.Errorf("failing control: %+v %+v", ctl, out[0])
	}
}
