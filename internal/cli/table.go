package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"

	"github.com/ravistakumar/slipcatch/internal/table"
)

// tableCmd writes the public table pages (docs/tools/<tool>.md, docs/table.md, docs/table.json)
// under --out from results folders, or with --check says whether those pages are current: exit 3
// when they are stale.
func tableCmd(e *Env, args []string) int {
	const usage = "table RESULTS... --out DIR [--check]"
	fl := flags("table")
	out := fl.String("out", "", "folder to write docs/ under, usually the repository root")
	check := fl.Bool("check", false, "write nothing; exit 3 if the pages under --out are stale")
	pos, code, done := e.parseOrRefuse("table", usage, fl, args)
	if done {
		return code
	}
	if len(pos) == 0 {
		return e.usageError("table", "name the results folders to read, such as results/; usage: slipcatch %s", usage)
	}
	if *out == "" {
		return e.usageError("table", "add --out DIR, the folder to write docs/ under (the repository root is .); usage: slipcatch %s", usage)
	}
	entries, err := table.Load(pos)
	if err != nil {
		var p *table.Problem
		if errors.As(err, &p) {
			fmt.Fprintf(e.Stdout, "slipcatch table: %v\n", p)
			fmt.Fprintf(e.Stdout, "slipcatch: no table pages written; fix the results folders first\n")
			return exitUnsure
		}
		if errors.Is(err, fs.ErrNotExist) {
			return e.usageError("table", "name results folders that exist; %v", err)
		}
		fmt.Fprintf(e.Stdout, "slipcatch table: could not read the results: %v\n", err)
		fmt.Fprintf(e.Stdout, "slipcatch: no table pages written; the results could not be read\n")
		return exitUnsure
	}
	table.Rebase(entries, *out)
	files := table.Files(entries)
	home, _ := os.UserHomeDir()
	if err := table.CheckPrivate(files, home); err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch table: %v\n", err)
		fmt.Fprintf(e.Stdout, "slipcatch: no table pages written; a page would quote a private path\n")
		return exitUnsure
	}
	tools := map[string]bool{}
	for _, en := range entries {
		tools[en.Tool] = true
	}
	nfiles := count(len(files), "file")
	what := fmt.Sprintf("for %s, %s (one per tool and system)", count(len(tools), "tool"), count(len(entries), "row"))
	if *check {
		stale, err := table.Stale(*out, files)
		if err != nil {
			fmt.Fprintf(e.Stdout, "slipcatch table: could not read the pages under %s: %v\n", *out, err)
			fmt.Fprintf(e.Stdout, "slipcatch: could not tell whether the table pages are current\n")
			return exitUnsure
		}
		if len(stale) > 0 {
			for _, p := range stale {
				fmt.Fprintf(e.Stdout, "stale: %s\n", p)
			}
			fmt.Fprintf(e.Stdout, "slipcatch: the table pages under %s are stale (%s); run slipcatch table %s --out %s\n",
				*out, count(len(stale), "file"), strings.Join(pos, " "), *out)
			return exitUnsure
		}
		fmt.Fprintf(e.Stdout, "slipcatch: the table pages under %s are current: %s %s\n", *out, nfiles, what)
		return exitOK
	}
	if err := table.Write(*out, files); err != nil {
		fmt.Fprintf(e.Stdout, "slipcatch table: could not write the pages: %v\n", err)
		fmt.Fprintf(e.Stdout, "slipcatch: the table pages under %s may be incomplete\n", *out)
		return exitUnsure
	}
	fmt.Fprintf(e.Stdout, "slipcatch: wrote %s under %s %s\n", nfiles, *out, what)
	return exitOK
}
