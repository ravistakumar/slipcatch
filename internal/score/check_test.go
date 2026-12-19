package score

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/ravistakumar/slipcatch/internal/runner"
)

// storedLines returns the stored jq run's lines, as maps so a test can change any field.
func storedLines(t testing.TB) []map[string]any {
	t.Helper()
	data, err := os.ReadFile(storedRuns)
	if err != nil {
		t.Fatal(err)
	}
	var out []map[string]any
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		var m map[string]any
		if err := json.Unmarshal(line, &m); err != nil {
			t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func joinLines(t testing.TB, ms []map[string]any) []byte {
	t.Helper()
	var b bytes.Buffer
	for _, m := range ms {
		line, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return b.Bytes()
}

// TestCraftedRunsAreErrors is R1 I8: a shortened fixture under unchanged file slips panicked in
// slip.Apply. Now ReadRuns names the line, and Score on such records returns an error.
func TestCraftedRunsAreErrors(t *testing.T) {
	type change func(ms []map[string]any) bool
	firstFileSlip := func(ms []map[string]any) map[string]any {
		for _, m := range ms {
			if s, ok := m["slip"].(map[string]any); ok && s["family"] == "file" {
				return m
			}
		}
		return nil
	}
	for name, ch := range map[string]change{
		"shortened fixture": func(ms []map[string]any) bool {
			for _, m := range ms {
				if m["role"] != "control" || m["case"] != "jq-json" {
					continue
				}
				for _, f := range m["fixture"].([]any) {
					f := f.(map[string]any)
					d := f["data"].(string)
					f["data"] = d[:len(d)/3]
					m["file_sha256"] = runner.BytesSHA256(runner.Text(f["data"].(string)))
				}
				return true
			}
			return false
		},
		"edit past the end": func(ms []map[string]any) bool {
			m := firstFileSlip(ms)
			m["slip"].(map[string]any)["edit"].(map[string]any)["offset"] = 1 << 20
			return true
		},
		"negative edit": func(ms []map[string]any) bool {
			m := firstFileSlip(ms)
			m["slip"].(map[string]any)["edit"].(map[string]any)["len"] = -5
			return true
		},
		"negative arg": func(ms []map[string]any) bool {
			for _, m := range ms {
				if s, ok := m["slip"].(map[string]any); ok && s["kind"] == "swap" {
					s["place"].(map[string]any)["arg"] = -1
					return true
				}
			}
			return false
		},
		"no slip": func(ms []map[string]any) bool {
			for _, m := range ms {
				if m["role"] == "slip" {
					delete(m, "slip")
					return true
				}
			}
			return false
		},
		"ran without captures": func(ms []map[string]any) bool {
			for _, m := range ms {
				if m["role"] == "slip" && m["status"] == "ran" {
					delete(m, "agent")
					return true
				}
			}
			return false
		},
		"slip before its control": func(ms []map[string]any) bool {
			ms[0], ms[1] = ms[1], ms[0]
			return true
		},
	} {
		ms := storedLines(t)
		if !ch(ms) {
			t.Fatalf("%s: nothing to change", name)
		}
		_, err := ReadRuns(bytes.NewReader(joinLines(t, ms)))
		if err == nil || !strings.Contains(err.Error(), "runs.jsonl line ") {
			t.Errorf("%s: ReadRuns gave %v, want an error naming the line", name, err)
		}
		// Records built in memory get the same checks from Score.
		var recs []runner.Record
		for _, m := range ms {
			b, _ := json.Marshal(m)
			var r runner.Record
			_ = json.Unmarshal(b, &r)
			recs = append(recs, r)
		}
		func() {
			defer func() {
				if p := recover(); p != nil {
					t.Errorf("%s: Score panicked: %v", name, p)
				}
			}()
			if _, err := Score(context.Background(), recs, Options{}); err == nil {
				t.Errorf("%s: Score accepted crafted records", name)
			}
		}()
	}
}

// FuzzReadAndScore: no runs.jsonl makes ReadRuns or Score panic.
func FuzzReadAndScore(f *testing.F) {
	data, err := os.ReadFile(storedRuns)
	if err != nil {
		f.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSpace(data), []byte("\n"))
	// Seeds: the control and a few slips of each case, small enough to mutate quickly.
	var seed bytes.Buffer
	for i, l := range lines {
		if i < 6 || bytes.Contains(l, []byte(`"family":"file"`)) && i%9 == 0 {
			seed.Write(l)
			seed.WriteByte('\n')
		}
	}
	f.Add(seed.Bytes())
	f.Add(append(append([]byte{}, lines[0]...), '\n'))
	f.Add([]byte(`{"role":"control","case":"a","status":"ran","separate":{},"agent":{}}` + "\n" + `{"role":"slip","case":"a","status":"ran","separate":{},"agent":{},"slip":{"family":"file","edit":{"offset":3,"len":1}}}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		recs, err := ReadRuns(bytes.NewReader(b))
		if err != nil {
			return
		}
		_, _ = Score(context.Background(), recs, Options{})
	})
}
