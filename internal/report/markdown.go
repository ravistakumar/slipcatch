package report

import (
	"fmt"
	"strings"
)

// FormatShare writes a share as "k/n, p% (lo–hi)", or "no data".
func FormatShare(s Share) string {
	if s.NoData || s.N == 0 {
		return "no data"
	}
	return fmt.Sprintf("%d/%d, %.1f%% (%.1f–%.1f)", s.K, s.N, s.Pct, s.Lo, s.Hi)
}

// Markdown returns scorecard.md.
func Markdown(sc Scorecard) string {
	var b strings.Builder
	p := func(format string, args ...any) { fmt.Fprintf(&b, format, args...) }
	p("# slipcatch scorecard\n\n")
	p("Lab slipcatch %s on %s/%s. Seed %d, at most %d slips per case, slip list %s.\n", sc.Lab, sc.OS, sc.Arch, sc.Seed, sc.Max, sc.Fingerprint)
	p("Rules: %s, %s, %s, %s.\n\n", sc.Rules.Places, sc.Rules.Suggestions, sc.Rules.S7, sc.Rules.J1)
	p("Each share is k of n, the percent, and a 95%% Wilson interval. Slips that could not tell (?) and\n")
	p("scores that do not apply (n-a) are left out of n. \"Refused\" means the exit status differs from\n")
	p("the control run's. \"Named or placed near the slip\" counts an argument slip whose slipped word\n")
	p("is in the head, and a file slip whose reported place is in the head and within 1 line of the\n")
	p("slip; places more than 1 line away are counted apart as \"placed far\".\n\n")
	p("## Headline (mechanical)\n\n")
	p("| Tool | Version | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Placed far | Fix passes (S5) |\n")
	p("|---|---|---|---|---|---|---|---|---|\n")
	for _, t := range sc.Tools {
		h := t.Headline
		p("| %s | %s | %d | %d | %s | %s | %s | %d | %s |\n", t.Tool, mdCell(strings.Join(t.Versions, "; ")), t.Slips, t.CouldNotTell,
			FormatShare(h.Refused), FormatShare(h.OnStderr), FormatShare(h.PlacedInHead), t.PlacedFar, FormatShare(h.FixPasses))
	}
	p("\nThe n of each share: refused, %s; error on stderr, %s; named or placed, %s; fix passes, %s.\n",
		Bases["refused"], Bases["on_stderr"], Bases["placed_in_head"], Bases["fix_passes"])
	for _, t := range sc.Tools {
		if t.NotRerun > 0 {
			p("\n%s: %s not judged because they were not rerun; fix passes leaves them out. `slipcatch score DIR --rerun CASES` reruns them.\n",
				t.Tool, countWord(t.NotRerun, "fix", "fixes"))
		}
	}
	p("\n## J1: the head says what to write (judged by rule)\n\n")
	p("Rule %s, %s. Kept apart from the mechanical shares. J1's \"places the slip\" part counts a\n", sc.J1Rule, sc.J1Note)
	p("place in the head at any distance from the slip, not only near it as the headline does.\n\n")
	p("| Tool | J1 passes (%s) |\n|---|---|\n", j1Label(sc))
	for _, t := range sc.Tools {
		p("| %s | %s |\n", t.Tool, FormatShare(t.J1))
	}
	for _, t := range sc.Tools {
		p("\n## %s by slip kind\n\n", t.Tool)
		p("| Kind | Slips | ? | Refused (S1) | Error on stderr (S2) | Named or placed near the slip in the head (S3/S4) | Fix passes (S5) | J1 (%s) |\n", j1Label(sc))
		p("|---|---|---|---|---|---|---|---|\n")
		for _, k := range t.Kinds {
			h := k.Headline
			p("| %s | %d | %d | %s | %s | %s | %s | %s |\n", k.Kind, k.Slips, k.CouldNotTell,
				FormatShare(h.Refused), FormatShare(h.OnStderr), FormatShare(h.PlacedInHead), FormatShare(h.FixPasses), FormatShare(k.J1))
		}
		p("\n%s, every score:\n\n| Score | pass | fail | n-a | ? |\n|---|---|---|---|---|\n", t.Tool)
		s := t.Scores
		for _, r := range []struct {
			name string
			c    Counts
		}{
			{"S1 refused", s.S1}, {"S2 error on stderr", s.S2}, {"S3 names the slip", s.S3}, {"S4 place distance", s.S4},
			{"S5 fix round trip", s.S5}, {"S6 quoted input verbatim", s.S6}, {"S7 last line agrees", s.S7},
			{"S8 noise before the message", s.S8}, {"J1 says what to write (" + j1Label(sc) + ")", s.J1},
		} {
			p("| %s | %d | %d | %d | %d |\n", r.name, r.c.Pass, r.c.Fail, r.c.NA, r.c.Unsure)
		}
	}
	return b.String()
}

// j1Label names J1's rule and its place rule, as in "rule j1 v1, any distance", so J1's places
// are not read as the headline's near rule.
func j1Label(sc Scorecard) string {
	return "rule " + sc.Rules.J1 + ", any distance"
}

// mdCell makes s safe inside a Markdown table cell.
func mdCell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.ReplaceAll(s, "\n", " ")
}

// fence returns a code fence longer than any run of backticks in s.
func fence(s string) string {
	longest, run := 0, 0
	for _, c := range s {
		if c == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	return strings.Repeat("`", max(3, longest+1))
}

// codeBlock returns s in a fenced block, ending with a newline.
func codeBlock(s string) string {
	if s != "" && !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	f := fence(s)
	return f + "text\n" + s + f + "\n"
}

// ShellQuote quotes one word for sh: as it is when it is plain, else in single quotes.
func ShellQuote(s string) string {
	if s == "" {
		return "''"
	}
	plain := true
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("-_./=:,+@%", c)) {
			plain = false
			break
		}
	}
	if plain {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ShellLine quotes argv as one sh command line.
func ShellLine(argv []string) string {
	q := make([]string, len(argv))
	for i, a := range argv {
		q[i] = ShellQuote(a)
	}
	return strings.Join(q, " ")
}

// countWord writes n and the word, singular or plural.
func countWord(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
