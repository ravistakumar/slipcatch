package cases

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// TestFormatRoundTrip: every starter case, written back with Format, parses to the same case.
func TestFormatRoundTrip(t *testing.T) {
	files, err := filepath.Glob("../../cases/*.cases")
	if err != nil || len(files) == 0 {
		t.Fatalf("no starter cases: %v", err)
	}
	n := 0
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		cs, ps := Parse(f, data)
		bad := map[string]bool{}
		for _, p := range ps {
			bad[p.ID] = true
		}
		for _, c := range cs {
			if bad[c.ID] {
				continue // TestStarterCasesLint reports it
			}
			n++
			back, problems := Parse(f, []byte(Format(c)))
			if len(problems) != 0 || len(back) != 1 {
				t.Errorf("%s: %v\n%s", c.ID, problems, Format(c))
				continue
			}
			c2 := *back[0]
			c1 := *c
			c1.Line, c2.Line = 0, 0
			a, _ := json.Marshal(c1)
			b, _ := json.Marshal(c2)
			if string(a) != string(b) {
				t.Errorf("%s does not round-trip:\n%s\n%s", c.ID, a, b)
			}
		}
	}
	if n == 0 {
		t.Error("no cases parsed")
	}
}
