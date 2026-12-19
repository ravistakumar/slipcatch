package score

import (
	"sort"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/slip"
)

// TestWorseOrder: J1 fail first, then not placed near the slip, then S8 fail, then more noise,
// then a bigger message, then case and slip ID.
func TestWorseOrder(t *testing.T) {
	n := func(i int) *int { return &i }
	mk := func(id string, j1 string, placed bool, s8 string, noise *int, total int) Line {
		l := Line{Case: "c", Slip: &slip.Slip{ID: id}, PlacedInHead: placed}
		l.J1.Outcome, l.S8.Outcome, l.S8.NoiseBytes, l.S8.TotalBytes = j1, s8, noise, total
		return l
	}
	want := []string{"a", "b", "c", "d", "e", "f", "g"}
	lines := []Line{
		mk("g", Pass, true, Pass, n(0), 10),
		mk("f", Fail, true, Pass, n(0), 10),
		mk("e", Fail, true, Pass, n(0), 50),
		mk("d", Fail, true, Pass, n(5), 10),
		mk("c", Fail, true, Fail, n(0), 10),
		mk("b", Fail, false, Pass, n(0), 10),
		mk("a", Fail, false, Fail, nil, 300),
	}
	sort.SliceStable(lines, func(i, j int) bool { return Worse(lines[i], lines[j]) })
	for i, l := range lines {
		if l.Slip.ID != want[i] {
			t.Fatalf("order %d is %s, want %s", i, l.Slip.ID, want[i])
		}
	}
	if NoiseBytes(lines[0]) != 300 {
		t.Error("no noise count means the whole message")
	}
}
