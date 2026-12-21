package cases

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const good = `# a comment
== jq-args
tool: jq
argv: ["jq", "--sort-keys", "--indent", "1", ".", "data.json"]
files: jq-data
slip-file: data.json
expect: 0
control-stderr: any
takes-value: --indent
protect: --sort-keys
slips: flag-typo drop-close
may-try: --sort-keys
needs: cat
os: any
care: no
version: ["jq", "--version"]
`

func TestParseGood(t *testing.T) {
	cs, ps := Parse("x.cases", []byte(good))
	if len(ps) != 0 {
		t.Fatalf("problems: %v", ps)
	}
	if len(cs) != 1 {
		t.Fatalf("got %d cases", len(cs))
	}
	c := cs[0]
	switch {
	case c.ID != "jq-args", c.Tool != "jq", len(c.Argv) != 6, c.Files != "jq-data", c.SlipFile != "data.json",
		c.ControlStderr != "any", !slices.Equal(c.TakesValue, []string{"--indent"}),
		!slices.Equal(c.Slips, []string{FlagTypo, DropClose}), !slices.Equal(c.Needs, []string{"cat"}),
		c.Care, c.OS != "any", !slices.Equal(c.Version, []string{"jq", "--version"}):
		t.Errorf("parsed wrongly: %+v", c)
	}
	if !c.Protected("--sort-keys") || !c.Protected("--no-color") || !c.Protected("-n") || c.Protected("--indent") {
		t.Error("protected tokens are wrong")
	}
}

func TestParseDefaults(t *testing.T) {
	cs, ps := Parse("x.cases", []byte("== a\ntool: jq\nargv: [\"jq\", \".\"]\nversion: [\"jq\", \"--version\"]\n"))
	if len(ps) != 0 {
		t.Fatalf("problems: %v", ps)
	}
	c := cs[0]
	if c.Expect != 0 || c.ControlStderr != "empty" || c.OS != "any" || c.Care || c.Slips != nil {
		t.Errorf("defaults wrong: %+v", c)
	}
}

// head is a valid case start that each bad-case test extends.
const head = "== a\ntool: jq\n"
const argvLine = "argv: [\"jq\", \"--indent\", \"1\", \".\"]\n"
const versionLine = "version: [\"jq\", \"--version\"]\n"

func TestParseProblems(t *testing.T) {
	tests := []struct {
		name, text, code string
	}{
		{"syntax", head + argvLine + versionLine + "this is not a key\n", CodeSyntax},
		{"header", "=a\ntool: jq\n" + argvLine + versionLine, CodeSyntax},
		{"indent", head + argvLine + versionLine + "  tool: jq\n", CodeSyntax},
		{"no space", head + argvLine + versionLine + "os:any\n", CodeSyntax},
		{"id", "== Bad_ID\ntool: jq\n" + argvLine + versionLine, CodeID},
		{"key", head + argvLine + versionLine + "colour: red\n", CodeKey},
		{"orphan", "tool: jq\n" + head + argvLine + versionLine, CodeOrphan},
		{"dup key", head + argvLine + versionLine + "tool: git\n", CodeDupKey},
		{"missing argv", head + versionLine, CodeMissing},
		{"missing version", head + argvLine, CodeMissing},
		{"missing tool", "== a\n" + argvLine + versionLine, CodeMissing},
		{"empty", head + argvLine + versionLine + "os:\n", CodeEmpty},
		{"space", head + argvLine + versionLine + "os: any \n", CodeSpace},
		{"crlf", "== a\r\ntool: jq\r\n" + argvLine + versionLine, CodeCRLF},
		{"utf8", head + argvLine + versionLine + "# \xff\n", CodeUTF8},
		{"tool", "== a\ntool: Big Tool\n" + argvLine + versionLine, CodeTool},
		{"argv json", head + "argv: jq .\n" + versionLine, CodeArgv},
		{"argv empty", head + "argv: []\n" + versionLine, CodeArgv},
		{"argv numbers", head + "argv: [\"jq\", 1]\n" + versionLine, CodeArgv},
		{"argv trailing", head + "argv: [\"jq\"] x\n" + versionLine, CodeArgv},
		{"program path", head + "argv: [\"/usr/bin/jq\", \".\"]\n" + "version: [\"/usr/bin/jq\"]\n", CodeProgram},
		{"needs path", head + argvLine + versionLine + "needs: ./x\n", CodeProgram},
		{"never-run program", head + "argv: [\"rm\", \"x\"]\nversion: [\"rm\", \"--version\"]\n", CodeNeverRun},
		{"never-run token", head + "argv: [\"git\", \"push\"]\nversion: [\"git\", \"--version\"]\n", CodeNeverRun},
		{"never-run needs", head + argvLine + versionLine + "needs: sudo\n", CodeNeverRun},
		{"protected subcommand", head + "argv: [\"make\", \"-n\", \"all\"]\nversion: [\"make\", \"--version\"]\nsubcommand: 1\n", CodeProtected},
		{"protected takes-value", head + "argv: [\"sed\", \"-i\", \"\", \"s/a/b/\", \"f\"]\nversion: [\"sed\", \"--version\"]\ntakes-value: -i\n", CodeProtected},
		{"files absolute", head + argvLine + versionLine + "files: /etc\n", CodeFiles},
		{"files escape", head + argvLine + versionLine + "files: ../x\n", CodeFiles},
		{"slip-file escape", head + argvLine + versionLine + "files: f\nslip-file: a/../../x\n", CodeSlipFile},
		{"slip-file without files", head + argvLine + versionLine + "slip-file: a.json\n", CodeSlipFile},
		{"expect", head + argvLine + versionLine + "expect: 300\n", CodeExpect},
		{"stderr", head + argvLine + versionLine + "control-stderr: some\n", CodeStderr},
		{"subcommand range", head + argvLine + versionLine + "subcommand: 9\n", CodeSubcommand},
		{"subcommand option", head + argvLine + versionLine + "subcommand: 1\n", CodeSubcommand},
		{"subcommand word", head + argvLine + versionLine + "subcommand: x\n", CodeSubcommand},
		{"takes-value not option", head + argvLine + versionLine + "takes-value: indent\n", CodeTakesValue},
		{"takes-value absent", head + argvLine + versionLine + "takes-value: --tab\n", CodeTakesValue},
		{"kind unknown", head + argvLine + versionLine + "slips: truncate\n", CodeKind},
		{"kind needs slip-file", head + argvLine + versionLine + "slips: drop-close\n", CodeKind},
		{"kind needs subcommand", head + argvLine + versionLine + "slips: subcommand-typo\n", CodeKind},
		{"kind needs takes-value", head + argvLine + versionLine + "slips: missing-value\n", CodeKind},
		{"os", head + argvLine + versionLine + "os: windows\n", CodeOS},
		{"care", head + argvLine + versionLine + "care: maybe\n", CodeCare},
		{"version json", head + argvLine + "version: jq --version\n", CodeVersion},
		{"version other program", head + argvLine + "version: [\"cat\", \"--version\"]\n", CodeVersion},
		{"env form", head + argvLine + versionLine + "env: DOCKER_HOST\n", CodeEnv},
		{"env bad name", head + argvLine + versionLine + "env: 1X=y\n", CodeEnv},
		{"env twice", head + argvLine + versionLine + "env: GH_HOST=a.invalid\nenv: gh_host=b.invalid\n", CodeEnv},
		{"env PATH", head + argvLine + versionLine + "env: PATH=/tmp\n", CodeEnv},
		{"env HOME", head + argvLine + versionLine + "env: HOME=$ROOT\n", CodeEnv},
		{"env TMPDIR", head + argvLine + versionLine + "env: TMPDIR=$ROOT\n", CodeEnv},
		{"env PWD", head + argvLine + versionLine + "env: PWD=x\n", CodeEnv},
		{"env SHLVL", head + argvLine + versionLine + "env: SHLVL=1\n", CodeEnv},
		{"env LANG", head + argvLine + versionLine + "env: LANG=en_US.UTF-8\n", CodeEnv},
		{"env LC_*", head + argvLine + versionLine + "env: LC_MESSAGES=de\n", CodeEnv},
		{"env TERM", head + argvLine + versionLine + "env: TERM=xterm\n", CodeEnv},
		{"env NO_COLOR", head + argvLine + versionLine + "env: NO_COLOR=\n", CodeEnv},
		{"env GIT_CONFIG*", head + argvLine + versionLine + "env: GIT_CONFIG_COUNT=1\n", CodeEnv},
		{"env GOTOOLCHAIN", head + argvLine + versionLine + "env: GOTOOLCHAIN=auto\n", CodeEnv},
		{"env GOPROXY", head + argvLine + versionLine + "env: GOPROXY=direct\n", CodeEnv},
		{"env CARGO_NET_OFFLINE", head + argvLine + versionLine + "env: CARGO_NET_OFFLINE=false\n", CodeEnv},
		{"env npm offline", head + argvLine + versionLine + "env: npm_config_offline=false\n", CodeEnv},
		{"env npm offline upper", head + argvLine + versionLine + "env: NPM_CONFIG_OFFLINE=false\n", CodeEnv},
		{"env PIP_NO_INDEX", head + argvLine + versionLine + "env: PIP_NO_INDEX=0\n", CodeEnv},
		{"env value $VAR", head + argvLine + versionLine + "env: DOCKER_CONFIG=$HOME/x\n", CodeEnvValue},
		{"env value ${ROOT}", head + argvLine + versionLine + "env: DOCKER_CONFIG=${ROOT}/x\n", CodeEnvValue},
		{"env value /Users/", head + argvLine + versionLine + "env: DOCKER_CONFIG=/Users/someone/x\n", CodeEnvValue},
		{"env value /home/", head + argvLine + versionLine + "env: DOCKER_CONFIG=unix:///home/someone/d.sock\n", CodeEnvValue},
		{"env value /var/folders/", head + argvLine + versionLine + "env: DOCKER_CONFIG=/var/folders/ab/T\n", CodeEnvValue},
		{"env value ~", head + argvLine + versionLine + "env: DOCKER_CONFIG=~/x\n", CodeEnvValue},
		{"env reserved DO_NOT_TRACK", head + argvLine + versionLine + "env: DO_NOT_TRACK=0\n", CodeEnv},
		{"env reserved GH_TELEMETRY", head + argvLine + versionLine + "env: GH_TELEMETRY=true\n", CodeEnv},
		{"env reserved GH_NO_UPDATE_NOTIFIER", head + argvLine + versionLine + "env: GH_NO_UPDATE_NOTIFIER=0\n", CodeEnv},
		{"env reserved NO_UPDATE_NOTIFIER", head + argvLine + versionLine + "env: NO_UPDATE_NOTIFIER=\n", CodeEnv},
		{"env reserved npm_config_update_notifier", head + argvLine + versionLine + "env: npm_config_update_notifier=true\n", CodeEnv},
		{"env reserved NPM_CONFIG_UPDATE_NOTIFIER", head + argvLine + versionLine + "env: NPM_CONFIG_UPDATE_NOTIFIER=true\n", CodeEnv},
		{"env reserved NEXT_TELEMETRY_DISABLED", head + argvLine + versionLine + "env: NEXT_TELEMETRY_DISABLED=0\n", CodeEnv},
		{"env reserved DOTNET_CLI_TELEMETRY_OPTOUT", head + argvLine + versionLine + "env: DOTNET_CLI_TELEMETRY_OPTOUT=0\n", CodeEnv},
		{"env reserved HOMEBREW_NO_ANALYTICS", head + argvLine + versionLine + "env: HOMEBREW_NO_ANALYTICS=0\n", CodeEnv},
		{"env value tcp", head + argvLine + versionLine + "env: DOCKER_HOST=tcp://10.0.0.1:2375\n", CodeEnvValue},
		{"env value http", head + argvLine + versionLine + "env: DOCKER_CONFIG=http://example.com\n", CodeEnvValue},
		{"env value https", head + argvLine + versionLine + "env: DOCKER_CONFIG=https://api.github.com/v3\n", CodeEnvValue},
		{"env value ssh", head + argvLine + versionLine + "env: DOCKER_CONFIG=ssh://git@github.com/x.git\n", CodeEnvValue},
		{"env value git", head + argvLine + versionLine + "env: DOCKER_CONFIG=git://github.com/x\n", CodeEnvValue},
		{"env value ftp", head + argvLine + versionLine + "env: DOCKER_CONFIG=ftp://ftp.example.org/f\n", CodeEnvValue},
		{"env value url inside text", head + argvLine + versionLine + "env: DOCKER_CONFIG=see https://example.com later\n", CodeEnvValue},
		{"env value invalid only inside host", head + argvLine + versionLine + "env: DOCKER_CONFIG=https://x.invalid.example.com\n", CodeEnvValue},
		{"env value second url", head + argvLine + versionLine + "env: DOCKER_CONFIG=https://a.invalid,https://example.com\n", CodeEnvValue},
		{"env value upper scheme", head + argvLine + versionLine + "env: DOCKER_CONFIG=HTTPS://example.com\n", CodeEnvValue},
		{"env value bare host", head + argvLine + versionLine + "env: GH_HOST=github.com\n", CodeEnvValue},
		{"env value bare host port", head + argvLine + versionLine + "env: GH_HOST=github.com:443\n", CodeEnvValue},
		{"env name not allowed", head + argvLine + versionLine + "env: GH_HOSTNAME=example.org\n", CodeEnv},
		{"env value bare host ip", head + argvLine + versionLine + "env: DOCKER_HOST=10.0.0.1\n", CodeEnvValue},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, ps := Parse("x.cases", []byte(tt.text))
			if !slices.Contains(Codes(ps), tt.code) {
				t.Errorf("want %s, got %v", tt.code, ps)
			}
		})
	}
}

func TestEveryCodeIsTested(t *testing.T) {
	src, err := os.ReadFile("problem.go")
	if err != nil {
		t.Fatal(err)
	}
	test, err := os.ReadFile("parse_test.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(src), "\n") {
		name, _, ok := strings.Cut(strings.TrimSpace(line), " ")
		if !ok || !strings.HasPrefix(name, "Code") || !strings.Contains(line, `"E-CASE-`) {
			continue
		}
		if !strings.Contains(string(test), name+")") && !strings.Contains(string(test), name+"}") && !strings.Contains(string(test), name+",") {
			t.Errorf("no test uses %s", name)
		}
	}
}

func TestNeverRun(t *testing.T) {
	refused := [][]string{
		{"rm", "-rf", "x"}, {"/bin/rm", "x"}, {"sudo", "ls"}, {"wget", "x"}, {"kubectl", "get"},
		{"git", "push"}, {"git", "fetch"}, {"git", "-C", "x", "pull"}, {"git", "clone", "u"},
		{"npm", "install"}, {"npm", "publish"}, {"npm", "exec", "x"}, {"cargo", "install", "x"},
		{"pip", "install", "x"}, {"uv", "pip", "install"}, {"gh", "repo", "clone"},
		{"docker", "run", "x"}, {"docker", "build", "."}, {"docker", "rm", "x"}, {"docker", "pull", "x"},
		{"xargs", "rm"}, {"find", ".", "-exec", "rm", "{}", ";"}, {"env", "/usr/bin/ssh", "h"},
	}
	for _, argv := range refused {
		if NeverRun(argv) == "" {
			t.Errorf("%q is allowed; it must be refused", argv)
		}
	}
	allowed := [][]string{
		{"git", "diff", "--no-index", "a", "b"}, {"jq", ".", "x.json"}, {"npm", "ls"},
		{"docker", "ps"}, {"cargo", "check"}, {"jq", "--arg", "run", "build"}, {"ls", "-rm"},
	}
	for _, argv := range allowed {
		if why := NeverRun(argv); why != "" {
			t.Errorf("%q is refused (%s); it must be allowed", argv, why)
		}
	}
}

// TestNeverRunUnderAnotherName: packages install rm, env and the rest a second time under a
// prefix (grm from Homebrew, gnurm on Ubuntu 26.04, uu-rm from uutils), and macOS finds RM where
// rm is. Those names are refused as the listed ones are. Homebrew's bare g counts only for the
// program itself: as another argv token gcp is a word, not GNU cp.
func TestNeverRunUnderAnotherName(t *testing.T) {
	refused := [][]string{
		{"gnurm", "-rf", "x"}, {"grm", "-rf", "x"}, {"uu-rm", "x"}, {"gnucp", "a", "b"}, {"gmv", "a", "b"},
		{"gdd", "if=a"}, {"gnuchmod", "777", "x"}, {"gchown", "0", "x"}, {"RM", "x"}, {"Sudo", "ls"},
		{"genv", "ls"}, {"gnuenv", "ls"}, {"gtimeout", "5", "ls"}, {"gxargs", "ls"}, {"ENV", "ls"},
		{"find", ".", "-exec", "gnurm", "{}", ";"}, {"find", ".", "-exec", "RM", "{}", ";"},
		{"find", ".", "-exec", "uu-rm", "{}", ";"}, {"busybox", "gnutime", "ls"}, {"busybox", "Time", "ls"},
		{"busybox", "uu-env", "ls"},
	}
	for _, argv := range refused {
		if NeverRun(argv) == "" {
			t.Errorf("%q is allowed; it must be refused", argv)
		}
	}
	// Names that only begin like a prefix are not aliases, and behind a bare g an argv token that
	// is not the program is a word.
	allowed := [][]string{
		{"git", "status"}, {"go", "vet", "./..."}, {"gofmt", "-l", "."}, {"gawk", "-f", "x.awk"},
		{"gmake", "-n"}, {"gtar", "-tf", "x.tar"}, {"gnuplot", "x.plt"}, {"ggrep", "x", "a.txt"},
		{"jq", "--arg", "g", "rm-list", "."}, {"grep", "-c", "genvelope", "a.txt"},
		{"gizmo", "--provider", "gcp"}, {"jq", "--arg", "cloud", "gcp", "."}, {"grep", "-c", "gdd", "a.txt"},
		{"grep", "-c", "gtime", "a.txt"},
	}
	for _, argv := range allowed {
		if why := NeverRun(argv); why != "" {
			t.Errorf("%q is refused (%s); it must be allowed", argv, why)
		}
	}
	for name, want := range map[string]string{"rm": "rm", "gnurm": "rm", "grm": "rm", "uu-rm": "rm", "Rm": "rm", "arm": "", "gnu": "", "g": "", "rmx": ""} {
		if got := NeverRunProgram(name); got != want {
			t.Errorf("NeverRunProgram(%q) = %q, want %q", name, got, want)
		}
	}
	if why := NeverRun([]string{"gnurm", "x"}); !strings.Contains(why, `"gnurm" is rm under another name, and rm is on the never-run list`) {
		t.Errorf("the refusal does not name rm: %s", why)
	}
	// A never-run program behind a prefix in needs fails lint as rm does: needs names programs.
	for _, name := range []string{"gnurm", "grm", "RM"} {
		text := head + argvLine + versionLine + "needs: " + name + "\n"
		if _, ps := Parse("x.cases", []byte(text)); len(ps) != 1 || ps[0].Code != CodeNeverRun {
			t.Errorf("%s in needs: %v", name, ps)
		}
	}
}

func TestIsProtected(t *testing.T) {
	for _, tok := range []string{"-n", "--dry-run", "--dry-run=yes", "--check", "--offline", "--", "-i", "--no-index", "--no-verify=1", "--keep"} {
		if !IsProtected(tok, []string{"--keep"}) {
			t.Errorf("%q is not protected", tok)
		}
	}
	for _, tok := range []string{"-N", "--stat", "--not", "--nope", "-ni", "--dry", "--checked", "x"} {
		if IsProtected(tok, []string{"--keep"}) {
			t.Errorf("%q is protected", tok)
		}
	}
}

func TestLint(t *testing.T) {
	dir := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(dir, "files", "ok"), 0o755))
	must(os.WriteFile(filepath.Join(dir, "files", "ok", "d.json"), []byte("[1]"), 0o644))
	must(os.MkdirAll(filepath.Join(dir, "files", "linked"), 0o755))
	must(os.Symlink("/etc/hosts", filepath.Join(dir, "files", "linked", "hosts")))
	text := `== a
tool: jq
argv: ["jq", ".", "d.json"]
files: ok
slip-file: d.json
version: ["jq", "--version"]

== a
tool: jq
argv: ["jq", "."]
version: ["jq", "--version"]

== b
tool: jq
argv: ["jq", "."]
files: none
version: ["jq", "--version"]

== c
tool: jq
argv: ["jq", "."]
files: ok
slip-file: other.json
version: ["jq", "--version"]

== d
tool: jq
argv: ["jq", "."]
files: linked
version: ["jq", "--version"]
`
	file := filepath.Join(dir, "x.cases")
	must(os.WriteFile(file, []byte(text), 0o644))
	all, ps, err := Load([]string{dir})
	must(err)
	want := map[string]string{"a": CodeDupID, "b": CodeFiles, "c": CodeSlipFile, "d": CodeFiles}
	got := map[string]string{}
	for _, p := range ps {
		got[p.ID] = p.Code
		if !strings.Contains(p.Error(), "["+p.Code+"]") {
			t.Errorf("Error() lacks the code: %s", p.Error())
		}
	}
	for id, code := range want {
		if got[id] != code {
			t.Errorf("case %s: want %s, got %q (all: %v)", id, code, got[id], ps)
		}
	}
	if n := len(Clean(all, ps)); n != 0 {
		t.Errorf("Clean kept %d cases; every case here has a problem", n)
	}
}

func TestFilesFolder(t *testing.T) {
	if _, err := Files([]string{t.TempDir()}); err == nil {
		t.Error("a folder without case files must be an error")
	}
	if _, err := Files([]string{filepath.Join(t.TempDir(), "nope")}); err == nil {
		t.Error("a missing path must be an error")
	}
}

func TestStarterCasesLint(t *testing.T) {
	_, ps, err := Load([]string{"../../cases"})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		t.Error(p.Error())
	}
}

func TestParseEnv(t *testing.T) {
	text := head + argvLine + versionLine + "env: DOCKER_HOST=unix://$ROOT/no-such.sock\nenv: GH_HOST=no-such-host.invalid\nenv: GH_TOKEN=\n"
	cs, ps := Parse("x.cases", []byte(text))
	if len(ps) != 0 {
		t.Fatalf("problems: %v", ps)
	}
	want := []string{"DOCKER_HOST=unix://$ROOT/no-such.sock", "GH_HOST=no-such-host.invalid", "GH_TOKEN="}
	if !slices.Equal(cs[0].Env, want) {
		t.Errorf("env = %q, want %q", cs[0].Env, want)
	}
	// Format writes the env lines back, so Parse(Format(c)) gives the same case.
	back, ps := Parse("y.cases", []byte(Format(cs[0])))
	if len(ps) != 0 || !slices.Equal(back[0].Env, want) {
		t.Errorf("round trip: %q %v", back[0].Env, ps)
	}
	for _, name := range []string{"PATH", "lc_all", "LC_CTYPE", "GIT_CONFIG_GLOBAL", "npm_config_offline", "Home"} {
		if !EnvReserved(name) {
			t.Errorf("%s is not reserved", name)
		}
	}
	for _, name := range []string{"DOCKER_HOST", "GH_HOST", "GIT_PAGER", "LCX", "GOFLAGS"} {
		if EnvReserved(name) {
			t.Errorf("%s is reserved", name)
		}
	}
}

// TestEnvAllowlist: the red team's PS4/SHELLOPTS case and the other names and values of R1 C2 and
// I4 are refused (SPEC A11).
func TestEnvAllowlist(t *testing.T) {
	for _, line := range []string{
		"SHELLOPTS=xtrace", "PS4=`/usr/bin/touch x`", "BASHOPTS=x", "ENV=$ROOT/work/e.sh", "BASH_ENV=$ROOT/work/e.sh",
		"CDPATH=x", "IFS=x", "PS1=x", "POSIXLY_CORRECT=1", "LD_PRELOAD=$ROOT/work/e.so", "DYLD_INSERT_LIBRARIES=x",
		"GIT_DIR=x", "GIT_EXTERNAL_DIFF=x", "GIT_SSH_COMMAND=sh -c id", "NODE_OPTIONS=--require x", "PYTHONPATH=x",
		"PERL5OPT=-Mstrict", "RUBYOPT=-rx", "GOFLAGS=-insecure", "npm_config_userconfig=x", "http_proxy=evil.example.com:3128",
		"XDG_CONFIG_HOME=x", "CURL_HOME=x", "SSH_AUTH_SOCK=x", "PAGER=cat", "TMP=x", "docker_host=unix://$ROOT/s",
	} {
		if msg, code := EnvLineProblem(line); code != CodeEnv {
			t.Errorf("%s: %q [%s], want %s", line, msg, code, CodeEnv)
		}
	}
	for _, line := range []string{
		"GH_TOKEN=ghp_xxx", "DOCKER_CONFIG=`id`", "DOCKER_CONFIG=$(id)", "DOCKER_CONFIG=a;b", "DOCKER_CONFIG=a|b",
		"DOCKER_CONFIG=a&b", "DOCKER_CONFIG=a\nb", "DOCKER_CONFIG=/users/someone/.docker", "DOCKER_CONFIG=/Users",
		"DOCKER_CONFIG=/USERS/x", "DOCKER_CONFIG=/home", "GH_CONFIG_DIR=/var/folders/ab/cd/T", "GH_CONFIG_DIR=/private/tmp/x",
		"DOCKER_HOST=//registry.example.com", "GH_HOST=//x", "DOCKER_HOST=tcp://evil.example.com:2375",
		// V1 minor 10 (SPEC A21): the config folders must be under $ROOT.
		"DOCKER_CONFIG=/etc", "GH_CONFIG_DIR=/opt/gh", "DOCKER_CONFIG=x/.docker", "GH_CONFIG_DIR=$ROOT/../x", "DOCKER_CONFIG=$ROOTX",
	} {
		if msg, code := EnvLineProblem(line); code != CodeEnvValue {
			t.Errorf("%s: %q [%s], want %s", line, msg, code, CodeEnvValue)
		}
	}
	for _, line := range []string{"DOCKER_CONFIG=$ROOT/home/.docker", "GH_CONFIG_DIR=$ROOT", "DOCKER_CONFIG="} {
		if msg, code := EnvLineProblem(line); code != "" {
			t.Errorf("%s: %q [%s], want no problem", line, msg, code)
		}
	}
	// The red team's case, lint-clean before: now refused.
	text := head + argvLine + versionLine + "env: SHELLOPTS=xtrace\nenv: PS4=`/usr/bin/touch $ROOT/x`\n"
	if _, ps := Parse("x.cases", []byte(text)); len(ps) != 2 {
		t.Errorf("PS4 case: %v", ps)
	}
}

func TestEnvValuesThatStayOffline(t *testing.T) {
	for _, line := range []string{
		"DOCKER_HOST=unix://$ROOT/no-such.sock", "GH_HOST=no-such-host.invalid", "GH_HOST=localhost",
		"GH_HOST=localhost:8080", "GH_HOST=No-Such.INVALID", "DOCKER_CONTEXT=https://api.no-such.invalid/v3",
		"DOCKER_CONTEXT=https://user@x.invalid:443/p?q=1", "GH_HOST=", "DOCKER_CONTEXT=a:b", "GH_CONFIG_DIR=$ROOT/home/gh",
		"DOCKER_CONTEXT=cfg", "DOCKER_CONFIG=$ROOT/home/.docker", "GH_TOKEN=",
	} {
		if msg, code := EnvLineProblem(line); msg != "" {
			t.Errorf("%s refused: %s [%s]", line, msg, code)
		}
	}
}
