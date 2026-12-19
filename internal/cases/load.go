package cases

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

// Ext is the extension of case files.
const Ext = ".cases"

// Files returns the case files named by paths: a file is taken as it is, a folder gives the
// *.cases files directly inside it, sorted by name.
func Files(paths []string) ([]string, error) {
	var out []string
	for _, p := range paths {
		info, err := os.Stat(p)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			out = append(out, p)
			continue
		}
		entries, err := os.ReadDir(p)
		if err != nil {
			return nil, err
		}
		var names []string
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), Ext) {
				names = append(names, filepath.Join(p, e.Name()))
			}
		}
		if len(names) == 0 {
			return nil, fmt.Errorf("%s holds no %s files", p, Ext)
		}
		sort.Strings(names)
		out = append(out, names...)
	}
	return out, nil
}

// Load reads and parses the case files named by paths and lints them together. It returns every
// case, with or without problems; err is set only when a file cannot be read.
func Load(paths []string) ([]*Case, []Problem, error) {
	files, err := Files(paths)
	if err != nil {
		return nil, nil, err
	}
	var all []*Case
	var problems []Problem
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			return nil, nil, err
		}
		cs, ps := Parse(f, data)
		all = append(all, cs...)
		problems = append(problems, ps...)
	}
	problems = append(problems, Lint(all)...)
	return all, problems, nil
}

// Lint runs the checks that need more than one case or the file system: IDs used twice, and
// fixture folders and slip files that are missing, are not plain, or hold links.
func Lint(all []*Case) []Problem {
	var problems []Problem
	report := func(c *Case, line int, code, msg string) {
		problems = append(problems, Problem{Code: code, File: c.File, Line: line, ID: c.ID, Msg: msg})
	}
	seen := map[string]*Case{}
	for _, c := range all {
		if first, dup := seen[c.ID]; dup && c.ID != "" {
			report(c, c.Line, CodeDupID, fmt.Sprintf("give this case another ID; %q is already used at %s:%d", c.ID, first.File, first.Line))
		} else {
			seen[c.ID] = c
		}
		if c.Files != "" {
			if msg := fixtureProblem(c.FilesDir()); strings.HasPrefix(msg, "remove ") {
				report(c, c.KeyLine("files"), CodeFiles, msg)
			} else if msg != "" {
				report(c, c.KeyLine("files"), CodeFiles, fmt.Sprintf("make files name a folder under files/ beside %s; %s", filepath.Base(c.File), msg))
			} else if src := c.SlipFileSource(); src != "" {
				info, err := os.Lstat(src)
				if err != nil || !info.Mode().IsRegular() {
					report(c, c.KeyLine("slip-file"), CodeSlipFile, fmt.Sprintf("make slip-file name a plain file inside files/%s; %q is not one", c.Files, c.SlipFile))
				}
			}
		}
	}
	return problems
}

// FixtureRefused are names a fixture may not hold, as a file or a folder (SPEC A13): repositories,
// whose config can run commands, and settings or credential files tools read on their own.
var FixtureRefused = []string{".git", ".hg", ".svn", ".npmrc", ".gitconfig", ".netrc", ".ssh", ".env"}

// fixtureProblem says what is wrong with a fixture folder, or returns "". A fixture must be a folder
// that holds only folders and plain files: a link could reach outside the run's root.
func fixtureProblem(dir string) string {
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return "it is not a folder"
	}
	bad := ""
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			bad = "it cannot be read"
			return fs.SkipAll
		}
		rel, _ := filepath.Rel(dir, p)
		if !d.IsDir() && !d.Type().IsRegular() {
			bad = fmt.Sprintf("it holds %s, which is a link or a special file", filepath.ToSlash(rel))
			return fs.SkipAll
		}
		if p != dir && slices.ContainsFunc(FixtureRefused, func(n string) bool { return strings.EqualFold(n, d.Name()) }) {
			bad = fmt.Sprintf("remove %s from the fixture: a fixture may not hold %s, in any letter case, which tools read as settings, credentials or a repository", filepath.ToSlash(rel), strings.Join(FixtureRefused, ", "))
			return fs.SkipAll
		}
		if d.IsDir() && bareRepo(p) {
			where := filepath.ToSlash(rel)
			if where == "." {
				where = "the fixture's top folder"
			}
			bad = fmt.Sprintf("remove HEAD or config from %s: a folder that holds both is read as a bare git repository", where)
			return fs.SkipAll
		}
		return nil
	})
	return bad
}

// bareRepo reports whether folder dir holds both a HEAD and a config entry, in any letter case:
// the layout git reads as a bare repository (SPEC A18).
func bareRepo(dir string) bool {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	head, config := false, false
	for _, e := range ents {
		head = head || strings.EqualFold(e.Name(), "HEAD")
		config = config || strings.EqualFold(e.Name(), "config")
	}
	return head && config
}

// Clean returns the cases that have no problem, in their original order.
func Clean(all []*Case, problems []Problem) []*Case {
	type key struct {
		file string
		id   string
	}
	bad := map[key]bool{}
	for _, p := range problems {
		bad[key{p.File, p.ID}] = true
	}
	var out []*Case
	for _, c := range all {
		if !bad[key{c.File, c.ID}] {
			out = append(out, c)
		}
	}
	return out
}
