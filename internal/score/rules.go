package score

import (
	"embed"
	"fmt"
	"regexp"
	"strings"
)

//go:embed rules/*.txt
var ruleFiles embed.FS

// A Pattern is one line of a rule file: an ID (or a part name) and its regular expression.
type Pattern struct {
	ID string
	Re *regexp.Regexp
}

// A RuleFile is one embedded data file: its version string and its patterns, in order.
type RuleFile struct {
	Version  string
	Patterns []Pattern
}

// Part returns the patterns whose ID is part, in order.
func (f RuleFile) Part(part string) []Pattern {
	var out []Pattern
	for _, p := range f.Patterns {
		if p.ID == part {
			out = append(out, p)
		}
	}
	return out
}

// Rules are the versioned data files the scores use.
type Rules struct {
	Places      RuleFile // S4 (and S6, S8): place patterns
	Suggestions RuleFile // S5 (and J1 T2): the suggestion grammar
	J1          RuleFile // J1: kind and pointer lexicons (S8 uses the kind lexicon)
	S7          RuleFile // S7: success and error lexicons
}

// Versions are the rule versions a score line records.
type Versions struct {
	Places      string `json:"places"`
	Suggestions string `json:"suggestions"`
	J1          string `json:"j1"`
	S7          string `json:"s7"`
}

// Versions returns the version strings of r.
func (r *Rules) Versions() Versions {
	return Versions{Places: r.Places.Version, Suggestions: r.Suggestions.Version, J1: r.J1.Version, S7: r.S7.Version}
}

// LoadRules reads and compiles the embedded rule files.
func LoadRules() (*Rules, error) {
	var r Rules
	for _, f := range []struct {
		name  string
		into  *RuleFile
		parts []string // allowed IDs; nil allows any
	}{
		{"places.txt", &r.Places, nil},
		{"suggestions.txt", &r.Suggestions, nil},
		{"j1.txt", &r.J1, []string{"kind", "pointer"}},
		{"s7.txt", &r.S7, []string{"success", "error"}},
	} {
		data, err := ruleFiles.ReadFile("rules/" + f.name)
		if err != nil {
			return nil, err
		}
		rf, err := ParseRuleFile(f.name, string(data), f.parts)
		if err != nil {
			return nil, err
		}
		*f.into = rf
	}
	for _, p := range r.Suggestions.Patterns {
		if p.Re.SubexpIndex("x") < 0 {
			return nil, fmt.Errorf("suggestions.txt: pattern %s has no group x", p.ID)
		}
	}
	return &r, nil
}

// MustRules is LoadRules for rule files that are part of the binary and checked by tests.
func MustRules() *Rules {
	r, err := LoadRules()
	if err != nil {
		panic(err)
	}
	return r
}

// ParseRuleFile reads one rule file: # comments, one "version: NAME vN" line first, then lines of
// an ID, one tab and a regular expression. parts, when not nil, lists the IDs allowed.
func ParseRuleFile(name, text string, parts []string) (RuleFile, error) {
	var f RuleFile
	for i, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		n := i + 1
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if f.Version == "" {
			v, ok := strings.CutPrefix(line, "version: ")
			if !ok || !regexp.MustCompile(`^[a-z0-9]+ v[0-9]+$`).MatchString(v) {
				return f, fmt.Errorf("%s:%d: start with a line \"version: NAME vN\"", name, n)
			}
			f.Version = v
			continue
		}
		id, expr, ok := strings.Cut(line, "\t")
		if !ok || id == "" || expr == "" {
			return f, fmt.Errorf("%s:%d: write an ID, one tab, then a regular expression", name, n)
		}
		if parts != nil && !contains(parts, id) {
			return f, fmt.Errorf("%s:%d: use one of %s; %q is not one", name, n, strings.Join(parts, ", "), id)
		}
		re, err := regexp.Compile(expr)
		if err != nil {
			return f, fmt.Errorf("%s:%d: %v", name, n, err)
		}
		f.Patterns = append(f.Patterns, Pattern{ID: id, Re: re})
	}
	if f.Version == "" || len(f.Patterns) == 0 {
		return f, fmt.Errorf("%s: no version line or no patterns", name)
	}
	return f, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
