package slip

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/cases"
)

// mk returns a case with argv and the given settings; kinds limits the slips to those kinds.
func mk(argv []string, kinds ...string) *cases.Case {
	c := &cases.Case{ID: "c", Argv: argv, OS: "any", ControlStderr: "empty", Version: []string{argv[0], "--version"}}
	if len(kinds) > 0 {
		c.Slips = kinds
	}
	return c
}

// brief is one slip as "ID original->slipped argv".
func brief(s Slip) string {
	return fmt.Sprintf("%s %q->%q %q", s.ID, s.Original, s.Slipped, s.Argv)
}

func briefs(list []Slip) []string {
	out := make([]string, len(list))
	for i, s := range list {
		out[i] = brief(s)
	}
	return out
}

func TestArgKinds(t *testing.T) {
	tests := []struct {
		name  string
		c     *cases.Case
		want  []string
		setup func(c *cases.Case)
	}{
		{
			name: "flag-typo swaps adjacent letters of the name only",
			c:    mk([]string{"git", "log", "--stat=5", "-p", "--ab"}, cases.FlagTypo),
			want: []string{
				`flag-typo@2:2 "--stat=5"->"--tsat=5" ["git" "log" "--tsat=5" "-p" "--ab"]`,
				`flag-typo@2:3 "--stat=5"->"--satt=5" ["git" "log" "--satt=5" "-p" "--ab"]`,
				`flag-typo@2:4 "--stat=5"->"--stta=5" ["git" "log" "--stta=5" "-p" "--ab"]`,
				`flag-typo@4:2 "--ab"->"--ba" ["git" "log" "--stat=5" "-p" "--ba"]`,
			},
		},
		{
			name: "flag-typo skips repeated letters, hyphens, digits and options after --",
			c:    mk([]string{"x", "--keep-all", "--a1b", "--", "--after"}, cases.FlagTypo),
			want: []string{
				`flag-typo@1:2 "--keep-all"->"--ekep-all" ["x" "--ekep-all" "--a1b" "--" "--after"]`,
				`flag-typo@1:4 "--keep-all"->"--kepe-all" ["x" "--kepe-all" "--a1b" "--" "--after"]`,
				`flag-typo@1:7 "--keep-all"->"--keep-lal" ["x" "--keep-lal" "--a1b" "--" "--after"]`,
			},
		},
		{
			name:  "subcommand-typo",
			c:     mk([]string{"go", "build", "./..."}, cases.SubcommandTypo),
			setup: func(c *cases.Case) { c.Subcommand = 1 },
			want: []string{
				`subcommand-typo@1:0 "build"->"ubild" ["go" "ubild" "./..."]`,
				`subcommand-typo@1:1 "build"->"biuld" ["go" "biuld" "./..."]`,
				`subcommand-typo@1:2 "build"->"bulid" ["go" "bulid" "./..."]`,
				`subcommand-typo@1:3 "build"->"buidl" ["go" "buidl" "./..."]`,
			},
		},
		{
			name:  "missing-value, both forms",
			c:     mk([]string{"git", "log", "-L", "5", "--format=%h", "--format", "x"}, cases.MissingValue),
			setup: func(c *cases.Case) { c.TakesValue = []string{"-L", "--format"} },
			want: []string{
				`missing-value@3 "5"->"" ["git" "log" "-L" "--format=%h" "--format" "x"]`,
				`missing-value@4 "--format=%h"->"--format" ["git" "log" "-L" "5" "--format" "--format" "x"]`,
				`missing-value@6 "x"->"" ["git" "log" "-L" "5" "--format=%h" "--format"]`,
			},
		},
		{
			name:  "missing-operand drops the last positional, not a value or the subcommand",
			c:     mk([]string{"jq", "--indent", "1", ".", "a.json", "--tab"}, cases.MissingOperand),
			setup: func(c *cases.Case) { c.TakesValue = []string{"--indent"} },
			want:  []string{`missing-operand@4 "a.json"->"" ["jq" "--indent" "1" "." "--tab"]`},
		},
		{
			name: "missing-operand after --",
			c:    mk([]string{"grep", "-e", "x", "--", "-file"}, cases.MissingOperand),
			want: []string{`missing-operand@4 "-file"->"" ["grep" "-e" "x" "--"]`},
		},
		{
			name: "swap never moves argv[0], never crosses --, skips equal tokens",
			c:    mk([]string{"x", "a", "a", "b", "--", "c", "d"}, cases.Swap),
			want: []string{
				`swap@2 "a b"->"b a" ["x" "a" "b" "a" "--" "c" "d"]`,
				`swap@5 "c d"->"d c" ["x" "a" "a" "b" "--" "d" "c"]`,
			},
		},
		{
			name:  "swap never moves a care tool's subcommand",
			c:     mk([]string{"docker", "ps", "--all", "--quiet"}, cases.Swap),
			setup: func(c *cases.Case) { c.Care, c.Subcommand = true, 1 },
			want:  []string{`swap@2 "--all --quiet"->"--quiet --all" ["docker" "ps" "--quiet" "--all"]`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setup != nil {
				tt.setup(tt.c)
			}
			got := briefs(Enumerate(tt.c, nil))
			if !slices.Equal(got, tt.want) {
				t.Errorf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(tt.want, "\n  "))
			}
		})
	}
}

func TestFileKinds(t *testing.T) {
	data := []byte("{\"a\": [1, 2],\n \"é\": (x; 'y')}\nq  r\ns t\n")
	tests := []struct {
		kind string
		want []string
	}{
		{cases.DropClose, []string{
			`drop-close@1:12 "]"->"" ["t"]`, `drop-close@2:15 ")"->"" ["t"]`, `drop-close@2:16 "}"->"" ["t"]`,
		}},
		{cases.DropOpen, []string{`drop-open@1:1 "{"->"" ["t"]`, `drop-open@1:7 "["->"" ["t"]`, `drop-open@2:8 "("->"" ["t"]`}},
		{cases.DropSeparator, []string{
			`drop-separator@1:9 ","->"" ["t"]`, `drop-separator@1:13 ","->"" ["t"]`, `drop-separator@2:10 ";"->"" ["t"]`,
		}},
		{cases.DropQuote, []string{
			`drop-quote@1:2 "\""->"" ["t"]`, `drop-quote@1:4 "\""->"" ["t"]`, `drop-quote@2:2 "\""->"" ["t"]`,
			`drop-quote@2:5 "\""->"" ["t"]`, `drop-quote@2:12 "'"->"" ["t"]`, `drop-quote@2:14 "'"->"" ["t"]`,
		}},
		// "q  r" has two spaces and "2]," then a newline: neither is a swap place.
		{cases.SwapTokens, []string{
			`swap-tokens@1:1 "{\"a\": [1,"->"[1, {\"a\":" ["t"]`,
			`swap-tokens@1:7 "[1, 2],"->"2], [1," ["t"]`,
			`swap-tokens@2:2 "\"é\": (x;"->"(x; \"é\":" ["t"]`,
			`swap-tokens@2:8 "(x; 'y')}"->"'y')} (x;" ["t"]`,
			`swap-tokens@4:1 "s t"->"t s" ["t"]`,
		}},
	}
	for _, tt := range tests {
		t.Run(tt.kind, func(t *testing.T) {
			c := mk([]string{"t"}, tt.kind)
			c.Files, c.SlipFile = "f", "d.txt"
			list := Enumerate(c, data)
			got := briefs(list)
			if !slices.Equal(got, tt.want) {
				t.Errorf("got\n  %s\nwant\n  %s", strings.Join(got, "\n  "), strings.Join(tt.want, "\n  "))
			}
			for _, s := range list {
				out := s.Apply(data)
				if string(out) == string(data) {
					t.Errorf("%s leaves the file as it was", s.ID)
				}
				if s.Kind != cases.SwapTokens && len(out) != len(data)-1 {
					t.Errorf("%s does not delete exactly one byte", s.ID)
				}
				if s.Kind == cases.SwapTokens && len(out) != len(data) {
					t.Errorf("%s changes the file's length", s.ID)
				}
				off := *s.Place.Offset
				if string(data[off:off+len(s.Original)]) != s.Original {
					t.Errorf("%s: the offset %d does not hold %q", s.ID, off, s.Original)
				}
				if s.Place.File != "d.txt" {
					t.Errorf("%s: place file %q", s.ID, s.Place.File)
				}
			}
		})
	}
}

func TestPlaceColumnsInCharacters(t *testing.T) {
	c := mk([]string{"t"}, cases.DropClose)
	c.Files, c.SlipFile = "f", "d.txt"
	list := Enumerate(c, []byte("ab\n\"éé\"]"))
	if len(list) != 1 {
		t.Fatalf("got %d slips", len(list))
	}
	p := list[0].Place
	if p.Line != 2 || p.Col != 7 || p.ColChar != 5 || *p.Offset != 9 {
		t.Errorf("place = line %d col %d char %d offset %d; want 2 7 5 9", p.Line, p.Col, p.ColChar, *p.Offset)
	}
}

// TestNeverTruncate checks every argument slip over many tokens: a typo keeps the token's length
// and letters and is never a prefix of the original; no slip makes a token shorter.
func TestNeverTruncate(t *testing.T) {
	argv := []string{"git", "status", "--porcelain", "--sort=refname", "--ab", "--x", "-v", "--format", "%h", "file"}
	c := mk(argv)
	c.Subcommand, c.TakesValue = 1, []string{"--format"}
	list := Enumerate(c, nil)
	if len(list) == 0 {
		t.Fatal("no slips")
	}
	for _, s := range list {
		if err := Verify(c, s); err != nil {
			t.Errorf("%s: %v", s.ID, err)
		}
		switch s.Kind {
		case cases.FlagTypo, cases.SubcommandTypo:
			orig := argv[s.Place.Arg]
			if len(s.Slipped) != len(orig) || s.Slipped == orig || strings.HasPrefix(orig, s.Slipped) {
				t.Errorf("%s: %q -> %q is not a same-length typo", s.ID, orig, s.Slipped)
			}
			a, b := []byte(orig), []byte(s.Slipped)
			slices.Sort(a)
			slices.Sort(b)
			if string(a) != string(b) {
				t.Errorf("%s: %q -> %q changes the letters", s.ID, orig, s.Slipped)
			}
		}
		for _, tok := range s.Argv {
			for _, o := range argv {
				if tok != o && len(tok) < len(o) && strings.HasPrefix(o, tok) && strings.HasPrefix(tok, "--") && !strings.Contains(o, "=") {
					t.Errorf("%s: %q is a cut-down %q", s.ID, tok, o)
				}
			}
		}
	}
	if !slices.ContainsFunc(list, func(s Slip) bool { return s.Slipped == "--porcelian" }) {
		t.Error("the --porcelian typo is missing")
	}
}

// TestNeverTouchProtected puts every built-in protected token and a case protect token next to
// slippable tokens and checks that no slip of any kind removes, edits or moves one.
func TestNeverTouchProtected(t *testing.T) {
	argv := []string{"tool", "sub", "-n", "--dry-run", "--check", "--offline", "-i", "--no-verify", "--keep", "--level", "3", "--name", "x", "-i", "--", "--offline", "y"}
	c := mk(argv)
	c.Subcommand = 1
	c.Protect = []string{"--keep"}
	c.TakesValue = []string{"--level", "--name"}
	list := Enumerate(c, nil)
	if len(list) == 0 {
		t.Fatal("no slips")
	}
	prot := map[int]string{}
	for i, tok := range argv {
		if c.Protected(tok) {
			prot[i] = tok
		}
	}
	for _, s := range list {
		if err := Verify(c, s); err != nil {
			t.Errorf("%s: %v", s.ID, err)
		}
		for i, tok := range prot {
			if s.Kind == cases.MissingValue || s.Kind == cases.MissingOperand {
				// One token goes; protected tokens after it shift left by one.
				j := i
				if i > s.Place.Arg && len(s.Argv) < len(argv) {
					j = i - 1
				}
				if s.Argv[j] != tok {
					t.Errorf("%s moves or edits protected %q", s.ID, tok)
				}
				continue
			}
			if s.Argv[i] != tok {
				t.Errorf("%s moves or edits protected %q at %d", s.ID, tok, i)
			}
		}
	}
	// The value of a protected option is never dropped, even when takes-value lists it: dropping
	// "bak" from "sed -i bak s/a/b/ f" would make "s/a/b/" the backup suffix.
	sed := mk([]string{"sed", "-i", "bak", "--in-place=bak", "s/a/b/", "f"}, cases.MissingValue)
	sed.TakesValue = []string{"-i"}
	sed.Protect = []string{"--in-place"}
	if got := Enumerate(sed, nil); len(got) != 0 {
		t.Errorf("slips drop the value of a protected option: %s", briefs(got))
	}
}

// TestMissingValueNeverFeedsTheNextToken checks that a dropped value never lets the option take the
// token after it when that token is protected or is the last one: "git grep --no-index -e TODO --
// a.txt" must not become "-e --".
func TestMissingValueNeverFeedsTheNextToken(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		takes   []string
		protect []string
		want    []string
	}{
		{"next is --", []string{"git", "grep", "--no-index", "-e", "TODO", "--", "a.txt", "b.txt"}, []string{"-e"}, nil, nil},
		{"next is a case protect token", []string{"tool", "--level", "3", "--keep", "x", "y"}, []string{"--level"}, []string{"--keep"}, nil},
		{"next is a built-in protected token", []string{"tool", "--level", "3", "--dry-run", "x"}, []string{"--level"}, nil, nil},
		{"next is the last token", []string{"grep", "-e", "TODO", "a.txt"}, []string{"-e"}, nil, nil},
		{"= form, next protected", []string{"tool", "--format=x", "--check", "f", "g"}, []string{"--format"}, nil, nil},
		{"= form, next last", []string{"tool", "--format=x", "f"}, []string{"--format"}, nil, nil},
		{"next is neither", []string{"jq", "--indent", "1", ".", "d.json"}, []string{"--indent"}, nil,
			[]string{`missing-value@2 "1"->"" ["jq" "--indent" "." "d.json"]`}},
		{"value is last, nothing follows", []string{"git", "log", "-L", "5"}, []string{"-L"}, nil,
			[]string{`missing-value@3 "5"->"" ["git" "log" "-L"]`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := mk(tt.argv, cases.MissingValue)
			c.TakesValue, c.Protect = tt.takes, tt.protect
			got := briefs(Enumerate(c, nil))
			if !slices.Equal(got, tt.want) && !(len(got) == 0 && len(tt.want) == 0) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
	// Verify refuses the git example even when another piece of code makes it.
	c := mk([]string{"git", "grep", "--no-index", "-e", "TODO", "--", "a.txt"})
	c.TakesValue = []string{"-e"}
	s := Slip{Kind: cases.MissingValue, Family: FamilyArg, Original: "TODO", Place: Place{Arg: 4},
		Argv: []string{"git", "grep", "--no-index", "-e", "--", "a.txt"}}
	if err := Verify(c, s); err == nil {
		t.Error("Verify accepted -e taking --")
	}
}

func TestVerifyRefusesBadSlips(t *testing.T) {
	argv := []string{"git", "diff", "--no-index", "-n", "5", "--stat", "a", "b"}
	c := mk(argv)
	edit := func(f func([]string) []string) []string { return f(slices.Clone(argv)) }
	tests := []struct {
		name string
		s    Slip
	}{
		{"changes the program", Slip{Kind: cases.Swap, Family: FamilyArg, Argv: edit(func(a []string) []string { a[0] = "gti"; return a })}},
		{"removes a protected token", Slip{Kind: cases.MissingOperand, Family: FamilyArg, Place: Place{Arg: 2}, Argv: edit(func(a []string) []string { return slices.Delete(a, 2, 3) })}},
		{"edits a protected token", Slip{Kind: cases.FlagTypo, Family: FamilyArg, Place: Place{Arg: 2}, Argv: edit(func(a []string) []string { a[2] = "--on-index"; return a })}},
		{"moves a protected token", Slip{Kind: cases.Swap, Family: FamilyArg, Place: Place{Arg: 2}, Argv: edit(func(a []string) []string { a[1], a[2] = a[2], a[1]; return a })}},
		{"drops a protected option's value", Slip{Kind: cases.MissingValue, Family: FamilyArg, Place: Place{Arg: 4}, Argv: edit(func(a []string) []string { return slices.Delete(a, 4, 5) })}},
		{"truncates", Slip{Kind: cases.FlagTypo, Family: FamilyArg, Place: Place{Arg: 5}, Argv: edit(func(a []string) []string { a[5] = "--sta"; return a })}},
		{"leaves argv alone", Slip{Kind: cases.Swap, Family: FamilyArg, Argv: slices.Clone(argv)}},
		{"file slip changes argv", Slip{Kind: cases.DropClose, Family: FamilyFile, Argv: edit(func(a []string) []string { a[6] = "c"; return a })}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := Verify(c, tt.s); err == nil {
				t.Error("Verify accepted it")
			}
		})
	}
}

func bigCase() (*cases.Case, []byte) {
	c := mk([]string{"jq", "--sort-keys", "--indent", "1", ".", "data.json"})
	c.ID = "big"
	c.TakesValue = []string{"--indent"}
	c.Files, c.SlipFile = "f", "data.json"
	return c, []byte(`{"a": [1, 2, 3], "b": {"c": "d", "e": [4, 5]}, "f": "g"}`)
}

func TestSample(t *testing.T) {
	c, data := bigCase()
	all := Enumerate(c, data)
	if len(all) < 30 {
		t.Fatalf("want many slips, got %d", len(all))
	}
	a := Sample(all, 1, 10)
	b := Sample(all, 1, 10)
	if len(a) != 10 || !slices.Equal(briefs(a), briefs(b)) {
		t.Fatal("sampling is not stable")
	}
	if slices.Equal(briefs(a), briefs(Sample(all, 2, 10))) {
		t.Error("another seed gives the same sample")
	}
	for i := 1; i < len(a); i++ {
		if a[i-1].order >= a[i].order {
			t.Error("the sample is not in enumeration order")
		}
	}
	// The sample of one case does not depend on the order of the list or on other cases.
	rev := slices.Clone(all)
	slices.Reverse(rev)
	if !slices.Equal(briefs(Sample(rev, 1, 10)), briefs(a)) {
		t.Error("the sample depends on the list order")
	}
	if got := Sample(all, 1, 0); len(got) != len(all) {
		t.Error("max 0 must keep every slip")
	}
	if got := Sample(all[:3], 1, 10); len(got) != 3 {
		t.Error("a short list must be kept whole")
	}
}

func TestEnumerationOrderAndIDs(t *testing.T) {
	c, data := bigCase()
	list := Enumerate(c, data)
	kinds := cases.AllKinds()
	seen := map[string]bool{}
	last := -1
	for _, s := range list {
		k := slices.Index(kinds, s.Kind)
		if k < last {
			t.Fatalf("%s comes after a later kind", s.ID)
		}
		last = k
		if seen[s.ID] {
			t.Errorf("ID %s used twice", s.ID)
		}
		seen[s.ID] = true
		if s.Case != "big" || !strings.HasPrefix(s.ID, s.Kind+"@") {
			t.Errorf("bad ID or case: %+v", s)
		}
	}
}

func TestSlipsKeyLimitsKinds(t *testing.T) {
	c, data := bigCase()
	c.Slips = []string{cases.DropQuote}
	for _, s := range Enumerate(c, data) {
		if s.Kind != cases.DropQuote {
			t.Errorf("%s is not allowed by slips", s.ID)
		}
	}
}

func TestFingerprint(t *testing.T) {
	c, data := bigCase()
	a := Sample(Enumerate(c, data), 1, 20)
	b := Sample(Enumerate(c, data), 1, 20)
	if Fingerprint(a) != Fingerprint(b) || !strings.HasPrefix(Fingerprint(a), "sha256:") || len(Fingerprint(a)) != 71 {
		t.Fatalf("fingerprint not stable: %s %s", Fingerprint(a), Fingerprint(b))
	}
	b[3].Slipped += "x"
	if Fingerprint(a) == Fingerprint(b) {
		t.Error("a changed slip keeps the fingerprint")
	}
	if Fingerprint(a) == Fingerprint(a[1:]) {
		t.Error("a shorter list keeps the fingerprint")
	}
}
