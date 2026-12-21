// Adapted from throwline internal/row/parse.go (Apache-2.0, same owner): the "== ID" and
// "key: value" block reader. Case files have no indented blocks, and their keys and checks differ.

package cases

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type keyKind int

const (
	oneValue   keyKind = iota // the key may appear once
	manyValues                // the key may appear any number of times
)

var keys = map[string]keyKind{
	"tool":           oneValue,
	"argv":           oneValue,
	"files":          oneValue,
	"slip-file":      oneValue,
	"expect":         oneValue,
	"control-stderr": oneValue,
	"subcommand":     oneValue,
	"takes-value":    manyValues,
	"protect":        manyValues,
	"slips":          oneValue,
	"may-try":        manyValues,
	"needs":          manyValues,
	"os":             oneValue,
	"care":           oneValue,
	"version":        oneValue,
	"env":            manyValues,
}

// keyOrder lists the keys in the order SPEC section 3 documents them, for messages.
const keyOrder = "tool, argv, files, slip-file, expect, control-stderr, subcommand, takes-value, protect, slips, may-try, needs, os, care, version, env"

// MaxID is the longest case ID, in bytes.
const MaxID = 64

var (
	idRe      = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	keyRe     = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	toolRe    = regexp.MustCompile(`^[a-z0-9][a-z0-9._+-]*$`)
	programRe = regexp.MustCompile(`^[A-Za-z0-9_+.][A-Za-z0-9_+.-]*$`)
)

// Parse reads one case file and checks each case on its own. Lint adds the checks across cases
// and against the file system.
//
// The format: "== ID" starts a case. "key: value" sets a key; the value is the rest of the line,
// raw. Lines starting with # and blank lines are ignored.
//
// Parse returns every case it found, including cases with problems; Clean drops those.
func Parse(file string, data []byte) ([]*Case, []Problem) {
	p := &parser{file: file}
	text := strings.TrimSuffix(string(data), "\n")
	var lines []string
	if text != "" {
		lines = strings.Split(text, "\n")
	}
	sawCR, sawBadUTF8 := false, false
	for i, raw := range lines {
		n := i + 1
		line, hadCR := strings.CutSuffix(raw, "\r")
		if (hadCR || strings.Contains(line, "\r")) && !sawCR {
			sawCR = true
			p.problem(n, CodeCRLF, "save the file with LF line ends; it has carriage returns (CRLF)")
		}
		if !utf8.ValidString(line) && !sawBadUTF8 {
			sawBadUTF8 = true
			p.problem(n, CodeUTF8, "save the file as UTF-8; this line holds bytes that are not UTF-8")
		}
		p.line(n, line)
	}
	p.endCase()
	return p.cases, p.problems
}

type parser struct {
	file     string
	cases    []*Case
	problems []Problem
	cur      *Case // the case being read, or nil before the first header
}

// problem records a problem at line n, belonging to the current case if there is one.
func (p *parser) problem(n int, code, msg string) {
	pr := Problem{Code: code, File: p.file, Line: n, Msg: msg}
	if p.cur != nil {
		pr.ID = p.cur.ID
	}
	p.problems = append(p.problems, pr)
}

func (p *parser) line(n int, s string) {
	switch {
	case strings.TrimSpace(s) == "", s[0] == '#':
		return
	case s[0] == ' ' || s[0] == '\t':
		p.problem(n, CodeSyntax, "remove the white space at the start of this line; keys start at the left edge")
	case strings.HasPrefix(s, "=="):
		p.header(n, s)
	default:
		p.keyLine(n, s)
	}
}

func (p *parser) header(n int, s string) {
	p.endCase()
	c := &Case{File: p.file, Line: n, ControlStderr: "empty", OS: "any", lines: map[string]int{}}
	p.cases = append(p.cases, c)
	p.cur = c
	id, ok := strings.CutPrefix(s, "== ")
	if !ok {
		c.ID = strings.TrimSpace(strings.TrimLeft(s, "="))
		p.problem(n, CodeSyntax, `write the case header as "== ID", two equals signs and one space`)
		return
	}
	c.ID = id
	if !ValidID(id) {
		p.problem(n, CodeID, fmt.Sprintf("use an ID of lowercase letters and digits in words joined by single hyphens, at most %d bytes; %q is not one", MaxID, id))
	}
}

func (p *parser) keyLine(n int, s string) {
	key, rest, found := strings.Cut(s, ":")
	switch {
	case !found || !keyRe.MatchString(key):
		p.problem(n, CodeSyntax, `write "key: value", "== ID", or a # comment; this line is none of these`)
		return
	case rest == "" || strings.TrimSpace(rest) == "":
		if p.cur == nil {
			p.problem(n, CodeOrphan, `start a case with "== ID" above this line; every key belongs to a case`)
			return
		}
		p.problem(n, CodeEmpty, fmt.Sprintf("give %s a value after %q; it is empty", key, key+": "))
		return
	case rest[0] != ' ':
		p.problem(n, CodeSyntax, fmt.Sprintf("put one space after %q, as in %q", key+":", key+": VALUE"))
		return
	}
	if p.cur == nil {
		p.problem(n, CodeOrphan, `start a case with "== ID" above this line; every key belongs to a case`)
		return
	}
	kind, known := keys[key]
	if !known {
		p.problem(n, CodeKey, fmt.Sprintf("use one of the keys %s; %q is not a key", keyOrder, key))
		return
	}
	if first, dup := p.cur.lines[key]; dup && kind != manyValues {
		p.problem(n, CodeDupKey, fmt.Sprintf("keep one %q; this case already has one at line %d", key+":", first))
		return
	}
	if _, ok := p.cur.lines[key]; !ok {
		p.cur.lines[key] = n
	}
	v := rest[1:]
	if strings.TrimRight(v, " \t") != v {
		p.problem(n, CodeSpace, fmt.Sprintf("remove the white space at the end of the %s line; values are taken as written", key))
		return
	}
	p.value(n, key, v)
}

func (p *parser) value(n int, key, v string) {
	c := p.cur
	switch key {
	case "tool":
		if !toolRe.MatchString(v) {
			p.problem(n, CodeTool, fmt.Sprintf("write tool as one lowercase name, such as git or jq; %q is not one", v))
			return
		}
		c.Tool = v
	case "argv", "version":
		list, err := jsonArgv(v)
		if err != nil {
			code := CodeArgv
			if key == "version" {
				code = CodeVersion
			}
			p.problem(n, code, fmt.Sprintf(`write %s as a JSON list of strings, such as ["jq", "--version"]; %v`, key, err))
			return
		}
		if key == "argv" {
			c.Argv = list
		} else {
			c.Version = list
		}
	case "files", "slip-file":
		if msg := relPathProblem(v); msg != "" {
			code := CodeFiles
			if key == "slip-file" {
				code = CodeSlipFile
			}
			p.problem(n, code, fmt.Sprintf("write %s as a relative path with / between names; %q %s", key, v, msg))
			return
		}
		if key == "files" {
			c.Files = v
		} else {
			c.SlipFile = v
		}
	case "expect":
		x, err := strconv.Atoi(v)
		if err != nil || x < 0 || x > 255 {
			p.problem(n, CodeExpect, fmt.Sprintf("write expect as the control's exit status, a number from 0 to 255; %q is not one", v))
			return
		}
		c.Expect = x
	case "control-stderr":
		if v != "empty" && v != "any" {
			p.problem(n, CodeStderr, fmt.Sprintf("write control-stderr as empty or any; %q is not one", v))
			return
		}
		c.ControlStderr = v
	case "subcommand":
		x, err := strconv.Atoi(v)
		if err != nil || x < 1 {
			p.problem(n, CodeSubcommand, fmt.Sprintf("write subcommand as the argv index of the subcommand, 1 or more; %q is not one", v))
			return
		}
		c.Subcommand = x
	case "takes-value":
		c.TakesValue = append(c.TakesValue, strings.Fields(v)...)
	case "protect":
		c.Protect = append(c.Protect, strings.Fields(v)...)
	case "may-try":
		c.MayTry = append(c.MayTry, strings.Fields(v)...)
	case "needs":
		for _, prog := range strings.Fields(v) {
			if !programRe.MatchString(prog) {
				p.problem(n, CodeProgram, fmt.Sprintf("write each needs value as a program name without a folder; %q is not one", prog))
				continue
			}
			c.Needs = append(c.Needs, prog)
		}
	case "slips":
		kinds := strings.Fields(v)
		all := AllKinds()
		for _, k := range kinds {
			if !slices.Contains(all, k) {
				p.problem(n, CodeKind, fmt.Sprintf("use slip kinds from %s; %q is not one", strings.Join(all, ", "), k))
				return
			}
		}
		c.Slips = kinds
	case "os":
		if v != "darwin" && v != "linux" && v != "any" {
			p.problem(n, CodeOS, fmt.Sprintf("write os as darwin, linux or any; %q is not one", v))
			return
		}
		c.OS = v
	case "env":
		if msg, code := envProblem(v, c.Env); msg != "" {
			p.problem(n, code, msg)
			return
		}
		c.Env = append(c.Env, v)
	case "care":
		if v != "yes" && v != "no" {
			p.problem(n, CodeCare, fmt.Sprintf("write care as yes or no; %q is not one", v))
			return
		}
		c.Care = v == "yes"
	}
}

// jsonArgv parses a JSON list of strings that has at least one item and no NUL bytes.
func jsonArgv(v string) ([]string, error) {
	var list []string
	dec := json.NewDecoder(strings.NewReader(v))
	if err := dec.Decode(&list); err != nil {
		return nil, fmt.Errorf("it does not parse (%v)", err)
	}
	if dec.More() {
		return nil, fmt.Errorf("it has text after the list")
	}
	if len(list) == 0 {
		return nil, fmt.Errorf("it is empty")
	}
	for i, s := range list {
		if strings.ContainsRune(s, 0) {
			return nil, fmt.Errorf("item %d holds a NUL byte", i)
		}
	}
	return list, nil
}

// relPathProblem says what is wrong with a relative slash path that must stay inside its folder,
// or returns "".
func relPathProblem(v string) string {
	switch {
	case strings.HasPrefix(v, "/"):
		return "is absolute"
	case strings.Contains(v, `\`):
		return "holds a backslash"
	case path.Clean(v) != v:
		return "is not in its shortest form"
	case v == "." || v == ".." || strings.HasPrefix(v, "../"):
		return "leaves its folder"
	}
	return ""
}

// ValidID reports whether id follows the ID rule: lowercase letters and digits in words joined by
// single hyphens, at most MaxID bytes.
func ValidID(id string) bool { return len(id) <= MaxID && idRe.MatchString(id) }

func (p *parser) endCase() {
	c := p.cur
	if c == nil {
		return
	}
	for _, k := range []struct{ key, msg string }{
		{"tool", `add a "tool:" line naming the tool for the table, such as git; every case needs one`},
		{"argv", `add an "argv:" line, a JSON list whose first item is the program; every case needs one`},
		{"version", `add a "version:" line, the JSON argv that prints the tool's version; every case needs one`},
	} {
		if !c.Has(k.key) {
			p.problem(c.Line, CodeMissing, k.msg)
		}
	}
	checkCase(c, func(line int, code, msg string) { p.problem(line, code, msg) })
	p.cur = nil
}

// checkCase runs the checks of one case that need no file system.
func checkCase(c *Case, report func(line int, code, msg string)) {
	if c.Argv != nil {
		line := c.KeyLine("argv")
		if !programRe.MatchString(c.Argv[0]) {
			report(line, CodeProgram, fmt.Sprintf("make argv[0] a program name without a folder, found on PATH; %q is not one", c.Argv[0]))
		}
		if c.Tool != "" && programRe.MatchString(c.Argv[0]) && c.Argv[0] != c.Tool && ArgvWrapper(c.Argv[:1]) == "" {
			report(line, CodeProgram, fmt.Sprintf("make argv[0] the case's tool %q; it is %q", c.Tool, c.Argv[0]))
		}
		if why := NeverRun(c.Argv); why != "" && (why == ArgvReach(c.Argv) || why == ArgvWrapper(c.Argv)) {
			report(line, CodeArgv, "change argv: "+why)
		} else if why != "" {
			report(line, CodeNeverRun, "remove this case: "+why+", and cases cannot override that list")
		} else if why := ArgvNetwork(c.Argv); why != "" && !c.Care {
			report(line, CodeArgv, "change argv or add \"care: yes\": "+why)
		}
	}
	if c.Argv != nil && !c.Care && NeedsCare(c.Programs()) {
		report(c.KeyLine("argv"), CodeCare, fmt.Sprintf("add \"care: yes\": %s reach a daemon, a registry or an account, so they run only with --allow-care", strings.Join(CarePrograms, ", ")))
	}
	for _, prog := range c.Needs {
		if as := listedAs(NeverRunPrograms, prog, true); as != "" {
			report(c.KeyLine("needs"), CodeNeverRun, fmt.Sprintf("remove %q from needs: it is %s, and cases cannot override that list", prog, OnNeverRunList(prog, as)))
		}
	}
	if c.Version != nil {
		line := c.KeyLine("version")
		declared := c.Argv != nil && (c.Version[0] == c.Argv[0] || slices.Contains(c.Needs, c.Version[0]))
		if !declared {
			report(line, CodeVersion, fmt.Sprintf("start version with argv[0] or a program from needs; %q is neither", c.Version[0]))
		}
		if why := NeverRun(c.Version); why != "" && (why == ArgvReach(c.Version) || why == ArgvWrapper(c.Version)) {
			report(line, CodeArgv, "change the version command: "+why)
		} else if why != "" {
			report(line, CodeNeverRun, "change the version command: "+why)
		} else if why := ArgvNetwork(c.Version); why != "" && !c.Care {
			report(line, CodeArgv, "change the version command: "+why)
		}
	}
	if c.SlipFile != "" && c.Files == "" {
		report(c.KeyLine("slip-file"), CodeSlipFile, `add a "files:" line; slip-file names a file inside the copy of that folder`)
	}
	if c.Subcommand > 0 && c.Argv != nil {
		line := c.KeyLine("subcommand")
		switch {
		case c.Subcommand >= len(c.Argv):
			report(line, CodeSubcommand, fmt.Sprintf("write subcommand as an argv index from 1 to %d; argv has no item %d", len(c.Argv)-1, c.Subcommand))
		case c.Protected(c.Argv[c.Subcommand]):
			report(line, CodeProtected, fmt.Sprintf("point subcommand at another word: argv[%d] is %q, a protected token that no slip may edit", c.Subcommand, c.Argv[c.Subcommand]))
		case strings.HasPrefix(c.Argv[c.Subcommand], "-"):
			report(line, CodeSubcommand, fmt.Sprintf("point subcommand at a word, not an option; argv[%d] is %q", c.Subcommand, c.Argv[c.Subcommand]))
		}
	}
	for _, opt := range c.TakesValue {
		line := c.KeyLine("takes-value")
		switch {
		case !strings.HasPrefix(opt, "-") || opt == "-" || opt == "--":
			report(line, CodeTakesValue, fmt.Sprintf("list options in takes-value, each starting with -; %q is not one", opt))
		case c.Protected(opt):
			report(line, CodeProtected, fmt.Sprintf("remove %q from takes-value: it is protected, and dropping its value would change what it does", opt))
		case c.Argv != nil && !hasOption(c.Argv, opt):
			report(line, CodeTakesValue, fmt.Sprintf("list only options that appear in argv in takes-value; %q does not", opt))
		}
	}
	for _, k := range c.Slips {
		line := c.KeyLine("slips")
		switch {
		case slices.Contains(FileKinds, k) && c.SlipFile == "":
			report(line, CodeKind, fmt.Sprintf("add a slip-file for the file slip %s, or remove it from slips", k))
		case k == SubcommandTypo && c.Subcommand == 0:
			report(line, CodeKind, "add a subcommand line for subcommand-typo, or remove it from slips")
		case k == MissingValue && len(c.TakesValue) == 0:
			report(line, CodeKind, "add a takes-value line for missing-value, or remove it from slips")
		}
	}
}

// hasOption reports whether argv holds opt, alone or as opt=value.
func hasOption(argv []string, opt string) bool {
	for _, t := range argv[1:] {
		if t == "--" {
			return false
		}
		if t == opt || strings.HasPrefix(t, opt+"=") {
			return true
		}
	}
	return false
}

var envNameRe = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// reservedEnv lists the names a case may not set: the fixed environment of SPEC section 6, the
// telemetry and update-check opt-outs, and the variables the shell sets itself. Names ending in *
// are prefixes. Case is ignored, because some tools (npm) read their variables in any case.
var reservedEnv = []string{
	"PATH", "HOME", "TMPDIR", "PWD", "SHLVL", "LANG", "LC_*", "TERM", "NO_COLOR", "GIT_CONFIG*",
	"GOTOOLCHAIN", "GOPROXY", "CARGO_NET_OFFLINE", "NPM_CONFIG_OFFLINE", "PIP_NO_INDEX",
	"DO_NOT_TRACK", "GH_TELEMETRY", "GH_NO_UPDATE_NOTIFIER", "NO_UPDATE_NOTIFIER",
	"NPM_CONFIG_UPDATE_NOTIFIER", "NEXT_TELEMETRY_DISABLED", "DOTNET_CLI_TELEMETRY_OPTOUT",
	"HOMEBREW_NO_ANALYTICS",
}

// EnvReserved reports whether a case may not set the variable name.
func EnvReserved(name string) bool {
	up := strings.ToUpper(name)
	for _, r := range reservedEnv {
		if pre, ok := strings.CutSuffix(r, "*"); ok && strings.HasPrefix(up, pre) || up == r {
			return true
		}
	}
	return false
}

// envProblem is EnvLineProblem plus the check that the case sets each name once.
func envProblem(v string, have []string) (string, string) {
	if msg, code := EnvLineProblem(v); msg != "" {
		return msg, code
	}
	name, _, _ := strings.Cut(v, "=")
	for _, h := range have {
		if n, _, _ := strings.Cut(h, "="); strings.EqualFold(n, name) {
			return fmt.Sprintf("set env %s once; this case already sets it", name), CodeEnv
		}
	}
	return "", ""
}

// EnvAllowed lists the only names a case may set (SPEC A11). Every other name, reserved or not, is
// refused, because shells and tools read too many variables to list the dangerous ones. NO_COLOR
// and the other fixed variables are set for every run already.
var EnvAllowed = []string{"DOCKER_HOST", "DOCKER_CONFIG", "DOCKER_CONTEXT", "GH_HOST", "GH_CONFIG_DIR", "GH_TOKEN"}

// envEmptyOnly lists allowed names whose value must be empty (a real token never goes in a case).
var envEmptyOnly = []string{"GH_TOKEN"}

// envRootOnly lists allowed names whose value is a folder: it must be under $ROOT (SPEC A21).
var envRootOnly = []string{"DOCKER_CONFIG", "GH_CONFIG_DIR"}

// envBadText are pieces of a value that a shell could run or chain.
var envBadText = []string{"`", "$(", ";", "|", "&", "\n", "\r"}

// envPrivateRe finds a path to this machine's home or temp folders, in any letter case (macOS file
// systems ignore case): /Users or /home as a path element, /var/folders, or /private/.
var envPrivateRe = regexp.MustCompile(`(?i)(/users|/home)(/|$|[^a-z0-9._-])|/var/folders|/private/`)

// rootPathRe finds a path under the run's root, which may hold home/ and tmp/.
var rootPathRe = regexp.MustCompile(`\$ROOT[^\s:,]*`)

// schemelessRe finds a scheme-less network address: // then a host, not after a scheme's colon.
var schemelessRe = regexp.MustCompile(`(^|[^:/])//[^/\s]`)

// EnvLineProblem says what is wrong with one env line, as written in the case (with $ROOT), and
// returns the code; it returns "" when the line is fine. The runner uses it too, so a line that
// skipped lint is still dropped.
func EnvLineProblem(v string) (string, string) {
	name, value, ok := strings.Cut(v, "=")
	switch {
	case !ok || !envNameRe.MatchString(name):
		return fmt.Sprintf("write env as NAME=VALUE, NAME made of letters, digits and _; %q is not one", v), CodeEnv
	case EnvReserved(name):
		return fmt.Sprintf("remove env %s: slipcatch already sets it for every run (or the shell does), and a case may add variables but never change those", name), CodeEnv
	case !slices.Contains(EnvAllowed, name):
		return fmt.Sprintf("remove env %s: a case may set only %s", name, strings.Join(EnvAllowed, ", ")), CodeEnv
	case slices.Contains(envEmptyOnly, name) && value != "":
		return fmt.Sprintf("write env %s= with an empty value; a case never holds a real token", name), CodeEnvValue
	case slices.Contains(envRootOnly, name) && value != "" &&
		(value != "$ROOT" && !strings.HasPrefix(value, "$ROOT/") || slices.Contains(strings.Split(value, "/"), "..")):
		return fmt.Sprintf("write env %s as a folder under $ROOT, such as $ROOT/home/.config; %q is not one", name, value), CodeEnvValue
	case strings.Contains(strings.ReplaceAll(value, "$ROOT", ""), "$"):
		return fmt.Sprintf("write env %s without $, except $ROOT for the run's root folder; %q has another", name, value), CodeEnvValue
	case strings.HasPrefix(value, "~"):
		return fmt.Sprintf("write env %s without a leading ~; the run's HOME is $ROOT/home", name), CodeEnvValue
	}
	for _, bad := range envBadText {
		if strings.Contains(value, bad) {
			return fmt.Sprintf("write env %s without %q; a value is data, never shell text", name, bad), CodeEnvValue
		}
	}
	if m := envPrivateRe.FindString(rootPathRe.ReplaceAllString(value, "")); m != "" {
		return fmt.Sprintf("write env %s without the path %q; a case must not reach this machine's home or temp folders, so use $ROOT", name, m), CodeEnvValue
	}
	if u := networkURL(value); u != "" {
		return fmt.Sprintf("write env %s without the network URL %q; use unix://$ROOT/... or a host that ends in .invalid", name, u), CodeEnvValue
	}
	if schemelessRe.MatchString(value) {
		return fmt.Sprintf("write env %s without a //host address; use unix://$ROOT/... or a host that ends in .invalid", name), CodeEnvValue
	}
	if hostVar(name) && !strings.Contains(value, "://") && value != "" && !offlineHost(value) {
		return fmt.Sprintf("give env %s a host that ends in .invalid, or localhost; %q could resolve", name, value), CodeEnvValue
	}
	return "", ""
}

// urlRe finds URLs: a scheme, "://", then the authority up to the first /, ?, #, comma or space.
var urlRe = regexp.MustCompile(`([A-Za-z][A-Za-z0-9+.-]*)://([^/?#,\s]*)`)

// networkURL returns the first URL in value that could reach a network, or "". unix:// sockets are
// local; any other scheme counts unless its host ends in .invalid, which never resolves (RFC 6761).
func networkURL(value string) string {
	for _, m := range urlRe.FindAllStringSubmatch(value, -1) {
		if strings.EqualFold(m[1], "unix") {
			continue
		}
		host := m[2]
		if at := strings.LastIndexByte(host, '@'); at >= 0 {
			host = host[at+1:]
		}
		if !strings.HasSuffix(strings.ToLower(stripPort(host)), ".invalid") {
			return m[0]
		}
	}
	return ""
}

// hostVar reports whether a variable holds a bare host name, as GH_HOST does.
func hostVar(name string) bool {
	up := strings.ToUpper(name)
	return strings.HasSuffix(up, "HOST") || strings.HasSuffix(up, "HOSTNAME")
}

// offlineHost reports whether a bare host (with an optional port) cannot reach another machine:
// localhost, or a name that ends in .invalid.
func offlineHost(v string) bool {
	// Only a plain host name, with an optional port, can be judged by its suffix: a value such as
	// "evil.example/x.invalid" or "evil.example?.invalid" ends in .invalid, but a tool may read the
	// host as evil.example.
	if !plainHost.MatchString(v) {
		return false
	}
	h := strings.ToLower(stripPort(v))
	return h == "localhost" || strings.HasSuffix(h, ".invalid")
}

// plainHost is a DNS host name made of letters, digits and inner hyphens, with an optional :port.
var plainHost = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*(:[0-9]{1,5})?$`)

// stripPort removes a :port from host, and the brackets of an IPv6 address.
func stripPort(host string) string {
	if strings.HasPrefix(host, "[") {
		if end := strings.IndexByte(host, ']'); end >= 0 {
			return host[1:end]
		}
	}
	if i := strings.LastIndexByte(host, ':'); i >= 0 {
		return host[:i]
	}
	return host
}
