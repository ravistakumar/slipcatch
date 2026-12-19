package score

import "testing"

func TestVersionLineSkipsBlankLines(t *testing.T) {
	cases := map[string]string{
		"\nThis is perl 5, version 34\n\nCopyright": "This is perl 5, version 34",
		"jq-1.7.1\n": "jq-1.7.1",
		"  \n\t\n":   "",
		"":           "",
	}
	for in, want := range cases {
		if got := versionLine(in); got != want {
			t.Errorf("versionLine(%q) = %q, want %q", in, got, want)
		}
	}
}
