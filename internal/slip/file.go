package slip

import (
	"bytes"
	"strconv"
	"unicode/utf8"

	"github.com/ravistakumar/slipcatch/internal/cases"
)

// dropBytes lists the bytes each drop kind deletes, one at a time.
var dropBytes = map[string]string{
	cases.DropClose:     ")]}",
	cases.DropOpen:      "([{",
	cases.DropSeparator: ",;",
	cases.DropQuote:     `"'`,
}

// fileSlips returns the file slips of one kind in data, in order of byte offset.
func fileSlips(c *cases.Case, kind string, data []byte) []Slip {
	var out []Slip
	if set, ok := dropBytes[kind]; ok {
		for off, b := range data {
			if bytes.IndexByte([]byte(set), b) < 0 {
				continue
			}
			out = append(out, fileSlip(c, kind, data, off, 1, "", string(b), ""))
		}
		return out
	}
	if kind != cases.SwapTokens {
		return nil
	}
	toks := tokens(data)
	for k := 0; k+1 < len(toks); k++ {
		a, b := toks[k], toks[k+1]
		if b.start != a.end+1 || data[a.end] != ' ' {
			continue // not separated by exactly one space on the same line
		}
		ta, tb := string(data[a.start:a.end]), string(data[b.start:b.end])
		if ta == tb {
			continue
		}
		out = append(out, fileSlip(c, kind, data, a.start, b.end-a.start, tb+" "+ta, ta+" "+tb, tb+" "+ta))
	}
	return out
}

func fileSlip(c *cases.Case, kind string, data []byte, off, n int, with, orig, slipped string) Slip {
	line, col, colChar := position(data, off)
	o := off
	return Slip{
		ID:       kind + "@" + strconv.Itoa(line) + ":" + strconv.Itoa(col),
		Kind:     kind,
		Family:   FamilyFile,
		Original: orig,
		Slipped:  slipped,
		Argv:     append([]string(nil), c.Argv...),
		Place:    Place{File: c.SlipFile, Line: line, Col: col, ColChar: colChar, Offset: &o},
		Edit:     &Edit{Offset: off, Len: n, With: with},
	}
}

// position returns the 1-based line, byte column and character column of byte offset off.
func position(data []byte, off int) (line, col, colChar int) {
	start := bytes.LastIndexByte(data[:off], '\n') + 1
	line = bytes.Count(data[:off], []byte{'\n'}) + 1
	return line, off - start + 1, utf8.RuneCount(data[start:off]) + 1
}

type span struct{ start, end int }

// tokens returns the runs of bytes that are not white space.
func tokens(data []byte) []span {
	var out []span
	start := -1
	for i, b := range data {
		ws := b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\v' || b == '\f'
		switch {
		case ws && start >= 0:
			out = append(out, span{start, i})
			start = -1
		case !ws && start < 0:
			start = i
		}
	}
	if start >= 0 {
		out = append(out, span{start, len(data)})
	}
	return out
}
