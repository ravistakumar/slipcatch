package cases

import (
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// NeverRunPrograms lists programs slipcatch never runs, whatever a case says (SPEC section 6).
var NeverRunPrograms = []string{
	"rm", "mv", "cp", "chmod", "chown", "dd", "sudo", "su", "doas", "brew", "apt", "apt-get", "yum",
	"dnf", "pacman", "kubectl", "terraform", "tofu", "ssh", "scp", "sftp", "rsync", "wget", "nc",
	"ncat", "telnet", "npx", "yarn", "pnpm", "pipx", "pip3", "gem",
}

// npmRefused are npm's commands that install, remove, link or run packages, with the aliases and
// typo forms npm itself accepts for them (npm's command list maps "isntall" to install).
var npmRefused = []string{
	"i", "in", "ins", "inst", "insta", "instal", "isnt", "isnta", "isntal", "isntall", "install",
	"add", "ci", "ic", "cit", "clean-install", "install-test", "install-ci-test", "it", "x",
	"up", "update", "udpate", "upgrade", "un", "uninstall", "unlink", "remove", "rm", "r", "link",
	"ln", "rebuild", "rb",
}

// WrapperPrograms run another program named in their own argv. A case names its tool itself, so
// slipcatch refuses them anywhere in argv: through them, a never-run or care program could hide
// behind an allowed name (SPEC A19).
var WrapperPrograms = []string{
	"env", "xargs", "nice", "nohup", "timeout", "sudo", "doas", "command", "exec", "time", "stdbuf", "chroot",
}

// CarePrograms need "care: yes" in every case that runs them: they reach a daemon, a registry or
// an account (SPEC A14).
var CarePrograms = []string{"docker", "podman", "npm", "npx", "yarn", "pnpm", "gh"}

// NeedsCare reports whether a case that runs the programs progs must say "care: yes".
func NeedsCare(progs []string) bool {
	for _, p := range progs {
		if CareProgram(filepath.Base(p)) {
			return true
		}
	}
	return false
}

// CareProgram reports whether a program of this name needs "care: yes", in any letter case: macOS
// finds NPM where npm is.
func CareProgram(name string) bool { return slices.Contains(CarePrograms, strings.ToLower(name)) }

// aliasPrefixes are the prefixes under which packages install the same programs a second time:
// GNU coreutils as gnurm (Ubuntu 26.04), uutils as uu-rm. programPrefix is a third, Homebrew's
// name for the GNU tools on macOS (grm, genv). It counts only for the name of a program that
// runs, because behind it stand ordinary words too: gcp is GNU cp and also a cloud provider.
var aliasPrefixes = []string{"gnu", "uu-"}

const programPrefix = "g"

// listedAs returns the entry of list that name stands for, or "": name itself in any letter case
// (macOS finds RM where rm is), or name without one of the alias prefixes. program says that name
// is the name of a program that runs (argv[0], a needs entry, a file on the way to the real file)
// and not some other argv token; only there does programPrefix count.
func listedAs(list []string, name string, program bool) string {
	name = strings.ToLower(name)
	if slices.Contains(list, name) {
		return name
	}
	for _, prefix := range aliasPrefixes {
		if rest, ok := strings.CutPrefix(name, prefix); ok && slices.Contains(list, rest) {
			return rest
		}
	}
	if rest, ok := strings.CutPrefix(name, programPrefix); ok && program && slices.Contains(list, rest) {
		return rest
	}
	return ""
}

// NeverRunProgram returns the entry of the never-run list that a program of this name stands for,
// or "" when it may run: the name itself in any letter case, or behind an alias prefix (gnurm, grm
// and uu-rm are rm).
func NeverRunProgram(name string) string { return listedAs(NeverRunPrograms, name, true) }

// WrapperProgram reports whether a program of this name runs another program named in its argv,
// in any letter case or behind an alias prefix (genv and gnuenv are env).
func WrapperProgram(name string) bool { return listedAs(WrapperPrograms, name, true) != "" }

// OnNeverRunList ends a sentence about the program or token name, which stands for the entry as
// (from NeverRunProgram): "on the never-run list", or the same with the entry's own name.
func OnNeverRunList(name, as string) string {
	if name == as {
		return "on the never-run list"
	}
	return as + " under another name, and " + as + " is on the never-run list"
}

// neverRunTokens maps a program to the argv tokens that make slipcatch refuse a case for it.
var neverRunTokens = map[string][]string{}

func init() {
	common := []string{"push", "fetch", "pull", "clone", "publish", "install", "exec"}
	for _, p := range []string{"git", "npm", "cargo", "pip", "uv", "docker", "gh"} {
		neverRunTokens[p] = append([]string(nil), common...)
	}
	neverRunTokens["docker"] = append(neverRunTokens["docker"], "run", "build", "rm")
	for _, t := range npmRefused {
		if !slices.Contains(neverRunTokens["npm"], t) {
			neverRunTokens["npm"] = append(neverRunTokens["npm"], t)
		}
	}
}

// NeverRun reports why argv must not run, or "" when the never-run list allows it. It looks at the
// program's base name, at every token that names a never-run program (so "xargs rm" is refused),
// at the tokens refused for the program, at "python3 -m pip", and at tokens that reach outside the
// run (ArgvReach). A name counts in any letter case and behind an alias prefix (listedAs): gnurm
// and uu-rm anywhere, grm as the program only, so that the word gcp stays an argument.
// It is a denylist of known hazards: the case author is still trusted.
func NeverRun(argv []string) string {
	if len(argv) == 0 {
		return "argv is empty"
	}
	prog := filepath.Base(argv[0])
	lower := strings.ToLower(prog) // macOS finds GIT where git is
	if as := listedAs(NeverRunPrograms, prog, true); as != "" {
		return "the program " + strconv.Quote(prog) + " is " + OnNeverRunList(prog, as)
	}
	if why := ArgvWrapper(argv); why != "" {
		return why
	}
	for i, tok := range argv[1:] {
		if as := listedAs(NeverRunPrograms, filepath.Base(tok), false); as != "" && !strings.HasPrefix(tok, "-") {
			if filepath.Base(tok) == as {
				return "the argv token " + strconv.Quote(tok) + " names a program on the never-run list"
			}
			return "the argv token " + strconv.Quote(tok) + " names " + OnNeverRunList(tok, as)
		}
		if slices.Contains(neverRunTokens[lower], tok) {
			return "the argv token " + strconv.Quote(tok) + " is never run with " + prog
		}
		if strings.HasPrefix(lower, "python") && (tok == "-mpip" || tok == "-mpip3" ||
			tok == "-m" && i+2 < len(argv) && (argv[i+2] == "pip" || argv[i+2] == "pip3")) {
			return prog + " -m pip installs packages, so it is never run"
		}
	}
	return ArgvReach(argv)
}

// ArgvWrapper reports a token that names a wrapper program (env, xargs, timeout ...), or "". The
// program's own name counts behind every alias prefix (genv), another token as listedAs says.
func ArgvWrapper(argv []string) string {
	for i, tok := range argv {
		if !strings.HasPrefix(tok, "-") && listedAs(WrapperPrograms, filepath.Base(tok), i == 0) != "" {
			if i == 0 {
				return "the program " + strconv.Quote(tok) + " runs another program; name the tool itself in argv[0]"
			}
			return "the argv token " + strconv.Quote(tok) + " names a program that runs another program"
		}
	}
	return ""
}

// ArgvRefused reports why argv may not run for a case, or "": NeverRun, and, unless the case says
// "care: yes", ArgvNetwork.
func ArgvRefused(argv []string, care bool) string {
	if why := NeverRun(argv); why != "" {
		return why
	}
	if !care {
		return ArgvNetwork(argv)
	}
	return ""
}

// ArgvReach reports an argv token that could reach outside the run's root, or returns "": an
// absolute path, a path that starts with ~, a path with a .. element, or a URL. A file: URL whose
// path is under $ROOT is allowed (curl cases). An option written as --name=value is checked by
// its value too, and so is a short option's attached value (-o/x). An absolute path or a ~ path
// anywhere after "=", "@", ":" or "," is refused too (-C/, @/etc/passwd, -Wl,-rpath,/x).
func ArgvReach(argv []string) string {
	for _, tok := range argv {
		for _, v := range tokenValues(tok) {
			if why := reach(v); why != "" {
				return "the argv token " + strconv.Quote(tok) + " " + why
			}
		}
		// The allowed file://$ROOT/ prefix would split into "//$ROOT/": take it out first.
		rest := rootFileURLRe.ReplaceAllString(tok, "file:R/")
		for i := 0; i < len(rest); i++ {
			if !strings.ContainsRune("=@:,", rune(rest[i])) {
				continue
			}
			if v := rest[i+1:]; strings.HasPrefix(v, "/") || strings.HasPrefix(v, "~") {
				return "the argv token " + strconv.Quote(tok) + " holds an absolute or ~ path after " + strconv.Quote(rest[i:i+1]) + "; use a path inside the run's work folder"
			}
		}
	}
	return ""
}

var rootFileURLRe = regexp.MustCompile(`(?i)file://\$ROOT/`)

// tokenValues returns tok and, for --name=value, the value, and for a short option with an
// attached value (-o/x, -C/), that value.
func tokenValues(tok string) []string {
	out := []string{tok}
	if strings.HasPrefix(tok, "-") {
		if _, v, ok := strings.Cut(tok, "="); ok {
			out = append(out, v)
		}
		if len(tok) > 2 && tok[1] != '-' {
			out = append(out, tok[2:])
		}
	}
	return out
}

// knownTLDs are top-level domains that name hosts and are rarely a file's extension (.sh, .pl,
// .py, .md, .rs, .cc and .in are left out on purpose).
var knownTLDs = []string{
	"com", "net", "org", "io", "dev", "app", "info", "biz", "edu", "gov", "mil", "int", "xyz", "online",
	"site", "cloud", "tech", "ai", "co", "us", "uk", "de", "fr", "jp", "cn", "ru", "eu", "ca", "au",
	"nl", "ch", "se", "es", "it", "br", "kr", "local", "internal", "test", "example", "invalid",
}

var (
	scpRe      = regexp.MustCompile(`^[^\s@/:]+@[^\s@/:]+:`)
	hostPathRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*(\.[A-Za-z0-9-]+)+:`)
	hostRe     = regexp.MustCompile(`^(?i)([a-z0-9][a-z0-9-]*(\.[a-z0-9-]+)*\.([a-z]+)|localhost)(:\d+)?(/\S*)?$`)
	ipRe       = regexp.MustCompile(`^(\d{1,3}(\.\d{1,3}){3}|\[[0-9A-Fa-f:]+\])(:\d+)?(/\S*)?$`)
)

// ArgvNetwork reports a token that looks like a network endpoint, or "" (SPEC A19). It applies to
// cases without "care: yes": scp-style user@host:path, host:path with a dotted host, --url, the
// value of curl's -x and of --proxy, and bare host names with a known top-level domain, localhost
// or an IP address. file://$ROOT/ URLs are not endpoints.
func ArgvNetwork(argv []string) string {
	curl := len(argv) > 0 && filepath.Base(argv[0]) == "curl"
	for i, tok := range argv {
		if i == 0 {
			continue
		}
		bad := func(what string) string {
			return "the argv token " + strconv.Quote(tok) + " " + what + "; a case without \"care: yes\" may not name a network address"
		}
		name, value, hasValue := strings.Cut(tok, "=")
		prev := argv[i-1]
		switch {
		case name == "--url" || name == "--proxy" || name == "--preproxy" || name == "--connect-to" || name == "--resolve":
			return bad("names a URL, a proxy or a host")
		case prev == "--url" || prev == "--proxy" || prev == "--preproxy" || curl && prev == "-x":
			return bad("is the value of " + prev)
		case curl && strings.HasPrefix(tok, "-x") && len(tok) > 2 && tok[1] != '-':
			return bad("sets a proxy")
		case strings.HasPrefix(tok, "-") && !hasValue:
			continue
		}
		vals := []string{tok}
		if strings.HasPrefix(tok, "-") && hasValue {
			vals = []string{value}
		}
		for _, v := range vals {
			switch {
			case scpRe.MatchString(v):
				return bad("looks like user@host:path")
			case hostPathRe.MatchString(v) && strings.Contains(strings.SplitN(v, ":", 2)[0], "."):
				return bad("looks like host:path")
			case ipRe.MatchString(v):
				return bad("looks like an IP address")
			}
			if m := hostRe.FindStringSubmatch(v); m != nil && (strings.EqualFold(m[1], "localhost") || slices.Contains(knownTLDs, strings.ToLower(m[3]))) {
				return bad("looks like a host name")
			}
		}
	}
	return ""
}

var urlSchemeRe = regexp.MustCompile(`(?i)^[a-z][a-z0-9+.-]*:`)

func reach(v string) string {
	low := strings.ToLower(v)
	switch {
	case strings.HasPrefix(low, "file:"):
		path := strings.TrimPrefix(v[len("file:"):], "//")
		if strings.HasPrefix(path, "$ROOT/") {
			return ""
		}
		return "is a file: URL outside $ROOT; write file://$ROOT/work/..."
	case strings.Contains(v, "://") || strings.HasPrefix(v, "//"):
		return "is a URL; a case may not name a network address"
	case urlSchemeRe.MatchString(v) && !strings.Contains(v, " ") && (strings.HasPrefix(low, "http:") || strings.HasPrefix(low, "https:") || strings.HasPrefix(low, "ssh:") || strings.HasPrefix(low, "git:") || strings.HasPrefix(low, "ftp:")):
		return "is a URL; a case may not name a network address"
	case strings.HasPrefix(v, "/"):
		return "is an absolute path; use a path inside the run's work folder"
	case strings.HasPrefix(v, "~"):
		return "starts with ~; the run's HOME is $ROOT/home"
	}
	for _, el := range strings.Split(filepath.ToSlash(v), "/") {
		if el == ".." {
			return "has a .. path element; keep paths inside the run's work folder"
		}
	}
	return ""
}

// BuiltinProtected lists the tokens no slip ever removes, edits or moves. Every option that starts
// with "--no-" is protected as well.
var BuiltinProtected = []string{"-n", "--dry-run", "--check", "--offline", "--", "-i"}

// Protected reports whether tok is protected for c: a built-in protected token, an option that
// starts with "--no-", or one of the case's protect tokens. A long option written as --name=value
// is protected when --name is.
func (c *Case) Protected(tok string) bool {
	return IsProtected(tok, c.Protect)
}

// IsProtected is Protected for a list of extra tokens.
func IsProtected(tok string, extra []string) bool {
	names := []string{tok}
	if strings.HasPrefix(tok, "--") {
		if name, _, ok := strings.Cut(tok, "="); ok {
			names = append(names, name)
		}
	}
	for _, n := range names {
		if slices.Contains(BuiltinProtected, n) || slices.Contains(extra, n) {
			return true
		}
		if strings.HasPrefix(n, "--no-") {
			return true
		}
	}
	return false
}
