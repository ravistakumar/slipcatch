package score

import (
	"bytes"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// A Found is one place a message reports, found by a place pattern or by a caret.
type Found struct {
	Pattern    string // pattern ID, or "caret"
	Start, End int    // byte offsets of the match in the text searched
	File       string // as the message wrote it; "" when the pattern names none
	Line, Col  int    // 1-based; 0 when the message gives none
	Pos        int    // 0-based byte offset (at-position); -1 when none
	Text       string // the matched text
}

// FindPlaces returns every place in text that a place pattern or a caret reports, in order of
// their start; at one start the earlier pattern of the list wins. file is the slipped file's
// content (nil when unknown): a caret place needs it to find its line.
func FindPlaces(text string, places RuleFile, file []byte) []Found {
	byStart := map[int]Found{}
	order := map[int]int{}
	for k, p := range places.Patterns {
		for _, m := range p.Re.FindAllStringSubmatchIndex(text, -1) {
			if _, taken := byStart[m[0]]; taken && order[m[0]] <= k {
				continue
			}
			f := Found{Pattern: p.ID, Start: m[0], End: m[1], Pos: -1, Text: text[m[0]:m[1]]}
			f.File = group(p.Re, text, m, "file")
			f.Line = atoi(group(p.Re, text, m, "line"))
			f.Col = atoi(group(p.Re, text, m, "col"))
			if s := group(p.Re, text, m, "pos"); s != "" {
				f.Pos = atoi(s)
			}
			byStart[m[0]], order[m[0]] = f, k
		}
	}
	for _, f := range caretPlaces(text, file) {
		if _, taken := byStart[f.Start]; !taken {
			byStart[f.Start] = f
		}
	}
	out := make([]Found, 0, len(byStart))
	for _, f := range byStart {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}

func group(re *regexp.Regexp, text string, m []int, name string) string {
	i := re.SubexpIndex(name)
	if i < 0 || m[2*i] < 0 {
		return ""
	}
	return text[m[2*i]:m[2*i+1]]
}

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// ForFile returns the first place in places that is about the slipped file: one that names no file,
// or names a file whose base name is the slipped file's. A position is turned into a line and a
// column with the slipped file's content; without the content it is left out.
func ForFile(places []Found, slipFile string, file []byte) (Found, bool) {
	base := path.Base(slipFile)
	for _, f := range places {
		if f.File != "" && path.Base(strings.ReplaceAll(f.File, `\`, "/")) != base {
			continue
		}
		if f.Pos >= 0 {
			if file == nil || f.Pos > len(file) {
				continue
			}
			f.Line, f.Col = lineCol(file, f.Pos)
		}
		if f.Line == 0 {
			continue
		}
		return f, true
	}
	return Found{}, false
}

// lineCol returns the 1-based line and byte column of the 0-based offset off in data.
func lineCol(data []byte, off int) (int, int) {
	start := bytes.LastIndexByte(data[:off], '\n') + 1
	return bytes.Count(data[:off], []byte{'\n'}) + 1, off - start + 1
}

// Lines of a message that quote input: a gutter line ("  12 | text") and a caret line under a
// quoted line.
var (
	gutterRe     = regexp.MustCompile(`^[ \t]*(\d+)[ \t]*\|[ \t]?(.*)$`)
	gutterOnlyRe = regexp.MustCompile(`^[ \t]*\|[ \t]*$`)
	caretRe      = regexp.MustCompile(`^[ \t]*(?:\d*[ \t]*\|[ \t]?)?[ \t]*\^[\^~-]*(?:\s.*)?$`)
)

// A Quote is a line of a message that quotes a line of the input.
type Quote struct {
	Start    int    `json:"-"`              // byte offset of the quoting line in the text
	Gutter   int    `json:"-"`              // bytes of gutter before the quoted text
	Line     int    `json:"line,omitempty"` // the input line the gutter names, or 0
	Text     string `json:"text"`
	Verbatim bool   `json:"verbatim"`
	FileLine int    `json:"file_line,omitempty"` // the input line it equals, or 0
}

// Quotes returns the lines of text that quote input: every gutter line with a line number, and the
// line above each caret line. Each is compared byte for byte with the file's lines: with a line
// number, with that line; without one, with any line.
func Quotes(text string, file []byte) []Quote {
	lines, starts := splitLines(text)
	fileLines := strings.Split(string(file), "\n")
	var out []Quote
	seen := map[int]bool{}
	add := func(i int) {
		if seen[i] {
			return
		}
		seen[i] = true
		q := Quote{Start: starts[i], Text: lines[i]}
		if m := gutterRe.FindStringSubmatch(lines[i]); m != nil {
			q.Line, q.Text = atoi(m[1]), m[2]
			q.Gutter = len(lines[i]) - len(m[2])
		}
		if q.Line > 0 {
			if q.Line <= len(fileLines) && fileLines[q.Line-1] == q.Text {
				q.Verbatim, q.FileLine = true, q.Line
			}
		} else {
			for k, fl := range fileLines {
				if fl == q.Text && fl != "" {
					q.Verbatim, q.FileLine = true, k+1
					break
				}
			}
		}
		out = append(out, q)
	}
	for i, l := range lines {
		if gutterRe.MatchString(l) {
			add(i)
			continue
		}
		if caretRe.MatchString(l) && strings.TrimSpace(strings.Trim(strings.TrimSpace(l), "|")) != "" {
			j := i - 1
			for j >= 0 && gutterOnlyRe.MatchString(lines[j]) {
				j--
			}
			if j >= 0 && strings.TrimSpace(lines[j]) != "" && !caretRe.MatchString(lines[j]) {
				add(j)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Start < out[j].Start })
	return out
}

// caretPlaces returns the place each caret line points at, when the line above it quotes an input
// line verbatim.
func caretPlaces(text string, file []byte) []Found {
	if file == nil {
		return nil
	}
	lines, starts := splitLines(text)
	quotes := Quotes(text, file)
	byStart := map[int]Quote{}
	for _, q := range quotes {
		byStart[q.Start] = q
	}
	var out []Found
	for i, l := range lines {
		if gutterRe.MatchString(l) || !caretRe.MatchString(l) {
			continue
		}
		j := i - 1
		for j >= 0 && gutterOnlyRe.MatchString(lines[j]) {
			j--
		}
		if j < 0 {
			continue
		}
		q, ok := byStart[starts[j]]
		if !ok || !q.Verbatim {
			continue
		}
		col := strings.IndexByte(l, '^') - q.Gutter + 1
		if col < 1 {
			col = 1
		}
		out = append(out, Found{Pattern: "caret", Start: starts[j], End: starts[i] + len(l), Line: q.FileLine, Col: col, Pos: -1,
			Text: lines[j] + "\n" + l})
	}
	return out
}

// splitLines returns the lines of text (without their line ends) and each line's start offset.
func splitLines(text string) ([]string, []int) {
	var lines []string
	var starts []int
	off := 0
	for off < len(text) {
		end := strings.IndexByte(text[off:], '\n')
		if end < 0 {
			end = len(text) - off
		}
		lines = append(lines, strings.TrimSuffix(text[off:off+end], "\r"))
		starts = append(starts, off)
		off += end + 1
	}
	return lines, starts
}
