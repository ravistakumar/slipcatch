package cases

import "testing"

func TestOfflineHostNeedsAPlainHostName(t *testing.T) {
	cases := map[string]bool{
		"no-such-host.invalid":      true,
		"no-such-host.invalid:8080": true,
		"localhost":                 true,
		"LOCALHOST:22":              true,
		"evil.example/x.invalid":    false,
		"evil.example?.invalid":     false,
		"evil.example#.invalid":     false,
		"user@evil.example.invalid": false,
		"evil.example%2f.invalid":   false,
		`evil.example\.invalid`:     false,
		"evil example.invalid":      false,
		"github.com":                false,
		"":                          false,
	}
	for in, want := range cases {
		if got := offlineHost(in); got != want {
			t.Errorf("offlineHost(%q) = %v, want %v", in, got, want)
		}
	}
}
