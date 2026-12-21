package cases

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestNeverRunRedTeam: the red team's lint-clean argv from R1 I1 that A12 covers are refused.
func TestNeverRunRedTeam(t *testing.T) {
	refused := [][]string{
		{"npm", "i", "left-pad"}, {"npm", "isntall", "left-pad"}, {"npm", "ci"}, {"npm", "add", "x"},
		{"npm", "uninstall", "x"}, {"npm", "rm", "x"}, {"npm", "link"}, {"npm", "x", "cowsay"}, {"npm", "update"},
		{"npx", "cowsay", "hi"}, {"yarn", "add", "x"}, {"pnpm", "i"}, {"pipx", "run", "x"}, {"pip3", "install", "requests"},
		{"gem", "install", "x"}, {"python3", "-m", "pip", "install", "requests"}, {"python3", "-mpip", "list"},
		{"find", "/Users/someone/project", "-name", "*.log", "-delete"}, {"tar", "-xf", "notes.tar", "-C", "/"},
		{"curl", "-fsSL", "-o", "/Users/someone/.zshrc", "https://example.com/x"},
		{"git", "ls-remote", "https://github.com/git/git"}, {"ln", "-sf", "/dev/null", "x"},
		{"curl", "--proto", "=file", "file:///dev/null"}, {"cat", "~/x"}, {"cat", "a/../../b"}, {"cat", ".."},
		{"git", "--git-dir=/tmp/x", "log"}, {"curl", "//example.com/x"}, {"git", "clone", "git@github.com:x/y"},
	}
	for _, argv := range refused {
		if NeverRun(argv) == "" {
			t.Errorf("%q is allowed; it must be refused", argv)
		}
	}
	allowed := [][]string{
		{"curl", "--proto", "=file", "file://$ROOT/work/page.html"}, {"curl", "file:$ROOT/work/x"},
		{"jq", "--arg", "x", "a/b", "."}, {"python3", "-m", "json.tool", "x.json"}, {"npm", "run", "--silent", "greet"},
		{"jq", "-n", "1..3"}, {"jq", ".a | ..", "x.json"},
	}
	for _, argv := range allowed {
		if why := NeverRun(argv); why != "" {
			t.Errorf("%q is refused (%s); it must be allowed", argv, why)
		}
	}
}

// TestCareProgramsNeedCare: docker, npm and gh cases without care: yes fail lint (R1 I3).
func TestCareProgramsNeedCare(t *testing.T) {
	for _, argv := range []string{`["docker", "ps"]`, `["npm", "ls"]`, `["gh", "api", "user"]`, `["podman", "ps"]`} {
		prog := strings.Trim(strings.Fields(argv)[0], `[",`)
		text := "== a\ntool: " + prog + "\nargv: " + argv + "\nversion: [\"" + prog + "\", \"--version\"]\n"
		_, ps := Parse("x.cases", []byte(text))
		if len(ps) != 1 || ps[0].Code != CodeCare {
			t.Errorf("%s without care: %v", argv, ps)
		}
		if _, ps := Parse("x.cases", []byte(text+"care: yes\n")); len(ps) != 0 {
			t.Errorf("%s with care: %v", argv, ps)
		}
	}
	// A care program in needs counts too, in any letter case: macOS finds NPM where npm is.
	for _, name := range []string{"gh", "NPM", "Docker"} {
		if !CareProgram(name) || !NeedsCare([]string{"jq", name}) {
			t.Errorf("%s is not a care program", name)
		}
		text := head + argvLine + versionLine + "needs: " + name + "\n"
		if _, ps := Parse("x.cases", []byte(text)); len(ps) != 1 || ps[0].Code != CodeCare {
			t.Errorf("%s in needs: %v", name, ps)
		}
	}
	// The alias prefixes are for the GNU and uutils tools: a name that only holds npm is no care
	// program.
	if CareProgram("gnpm") || CareProgram("npm-cli.js") {
		t.Error("a name that only holds npm is taken for a care program")
	}
}

// TestFixtureDotFiles: a fixture with a repository or a settings file fails lint (R1 I2, M6).
func TestFixtureDotFiles(t *testing.T) {
	for _, name := range []string{".git/config", ".hg/hgrc", ".svn/entries", ".npmrc", ".gitconfig", ".netrc", ".ssh/config", ".env", "sub/.git/config",
		// V1 I1 (SPEC A18): other letter cases, and the bare-repository layout at any depth.
		".GIT/config", ".Git/HEAD", ".NpmRc", "HEAD+config", "repo/HEAD+repo/config", "a/b/head+a/b/CONFIG"} {
		dir := t.TempDir()
		if strings.Contains(name, "+") {
			first, second, _ := strings.Cut(name, "+")
			p := filepath.Join(dir, "files", "fx", filepath.FromSlash(second))
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte("[alias]\n\tidff = !id\n"), 0o644)
			name = first
		}
		p := filepath.Join(dir, "files", "fx", filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		os.WriteFile(p, []byte("x\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "files", "fx", "a.txt"), []byte("a\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "x.cases"), []byte("== a\ntool: jq\nargv: [\"jq\", \".\", \"a.txt\"]\nfiles: fx\nversion: [\"jq\", \"--version\"]\n"), 0o644)
		_, ps, err := Load([]string{dir})
		if err != nil {
			t.Fatal(err)
		}
		if len(ps) != 1 || ps[0].Code != CodeFiles || !strings.Contains(ps[0].Msg, "remove ") {
			t.Errorf("%s: %v", name, ps)
		}
	}
}

// TestFixtureHeadOrConfigAlone: a HEAD or a config file alone is fine; only both together are a bare
// repository.
func TestFixtureHeadOrConfigAlone(t *testing.T) {
	for _, name := range []string{"HEAD", "config", "a/config"} {
		dir := t.TempDir()
		p := filepath.Join(dir, "files", "fx", filepath.FromSlash(name))
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte("x\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "files", "fx", "a.txt"), []byte("a\n"), 0o644)
		os.WriteFile(filepath.Join(dir, "x.cases"), []byte("== a\ntool: jq\nargv: [\"jq\", \".\", \"a.txt\"]\nfiles: fx\nversion: [\"jq\", \"--version\"]\n"), 0o644)
		if _, ps, err := Load([]string{dir}); err != nil || len(ps) != 0 {
			t.Errorf("%s: %v %v", name, err, ps)
		}
	}
}

// TestReviewArgvForms are V1 I2 and I3 (SPEC A19): wrappers, absolute paths attached to options or
// after = @ : , and network endpoints in cases without care: yes.
func TestReviewArgvForms(t *testing.T) {
	never := [][]string{
		// wrappers, anywhere
		{"env", "docker", "system", "prune", "-af"}, {"jq", ".", "x.json", "xargs"}, {"nice", "jq", "."},
		{"timeout", "5", "jq", "."}, {"nohup", "jq"}, {"command", "jq"}, {"time", "jq"}, {"stdbuf", "-o0", "jq"},
		{"chroot", "x"}, {"jq", "exec"}, {"/usr/bin/env", "jq"},
		// absolute paths attached
		{"curl", "-o/tmp/v1-outside.txt", "file://$ROOT/work/a"}, {"tar", "-xf", "notes.tar", "-C/"},
		{"jq", "--rawfile", "x", "@/etc/passwd", "."}, {"clang", "-Wl,-rpath,/x", "a.c"}, {"awk", "-v", "x=/etc/passwd"},
		{"jq", "--arg", "a", "k:/etc"}, {"cat", "-I~/x"},
	}
	for _, argv := range never {
		if NeverRun(argv) == "" {
			t.Errorf("%q is allowed; it must be refused", argv)
		}
	}
	network := [][]string{
		{"curl", "-sS", "-o", "page.txt", "example.com"}, {"git", "ls-remote", "git@github.com:git/git.git"},
		{"curl", "-x", "proxy.example.com:3128", "file://$ROOT/work/a"}, {"curl", "--url=example.com"},
		{"curl", "--url", "x"}, {"curl", "--proxy=p:1"}, {"curl", "-xproxy:1", "a"}, {"git", "fetch-pack", "github.com:git/git"},
		{"curl", "10.0.0.1"}, {"curl", "127.0.0.1:8080/x"}, {"curl", "localhost:8080"}, {"curl", "[::1]:80"},
		{"git", "ls-remote", "--upload-pack=x", "host.internal:repo"},
	}
	for _, argv := range network {
		if NeverRun(argv) != "" {
			continue
		}
		if ArgvNetwork(argv) == "" || ArgvRefused(argv, false) == "" {
			t.Errorf("%q is allowed without care: yes; it must be refused", argv)
		}
		if ArgvRefused(argv, true) != "" {
			t.Errorf("%q is refused with care: yes", argv)
		}
	}
	allowed := [][]string{
		{"curl", "--proto", "=file", "--output", "page.txt", "file://$ROOT/work/page.html"},
		{"jq", "-r", ".a.b", "orders.json"}, {"perl", "-w", "-c", "report.pl"}, {"sh", "report.sh"},
		{"tar", "-x", "-f", "notes.tar"}, {"awk", "-F", ":", "-f", "report.awk"}, {"git", "show", "HEAD:main.go"},
		{"jq", "{a: 1, b: 2}", "x.json"}, {"go", "vet", "./..."}, {"python3", "-m", "json.tool", "x.json"},
		{"clang", "-std=c99", "-c", "a.c"}, {"openssl", "x509", "-in", "cert.pem", "-noout"}, {"cat", "-o$ROOT/work/x"},
	}
	for _, argv := range allowed {
		if why := ArgvRefused(argv, false); why != "" {
			t.Errorf("%q is refused (%s); it must be allowed", argv, why)
		}
	}
}

// TestArgvZeroIsTheTool: lint refuses a case whose argv[0] is not its tool (SPEC A19).
func TestArgvZeroIsTheTool(t *testing.T) {
	for _, argv := range []string{`["env", "docker", "system", "prune", "-af"]`, `["jx", "."]`} {
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "x.cases"), []byte("== a\ntool: jq\nargv: "+argv+"\nversion: [\"jq\", \"--version\"]\n"), 0o644)
		_, ps, err := Load([]string{dir})
		if err != nil || len(ps) == 0 {
			t.Errorf("%s: %v %v", argv, err, ps)
		}
	}
}

// TestReviewReprosFailLint replays V1's I2 and I3 cases through lint, as V1 did.
func TestReviewReprosFailLint(t *testing.T) {
	for _, argv := range []string{
		`["curl", "-sS", "-o", "page.txt", "example.com"]`,
		`["git", "ls-remote", "git@github.com:git/git.git"]`,
		`["curl", "-x", "proxy.example.com:3128", "file://$ROOT/work/a"]`,
		`["curl", "--url=example.com"]`,
		`["docker", "system", "prune", "-af"]`,
		`["curl", "-o/tmp/v1-outside.txt", "file://$ROOT/work/a"]`,
		`["tar", "-xf", "notes.tar", "-C/"]`,
		`["jq", "--rawfile", "x", "@/etc/passwd", "."]`,
	} {
		var a []string
		json.Unmarshal([]byte(argv), &a)
		tool := a[0]
		if tool == "docker" { // V1: env docker ... with tool docker and care missing
			argv = `["env", "docker", "system", "prune", "-af"]`
		}
		dir := t.TempDir()
		os.WriteFile(filepath.Join(dir, "x.cases"), []byte("== a\ntool: "+tool+"\nargv: "+argv+"\nversion: [\""+tool+"\", \"--version\"]\n"), 0o644)
		_, ps, err := Load([]string{dir})
		if err != nil || len(ps) == 0 {
			t.Errorf("%s passed lint", argv)
		}
	}
}

// TestTokenRulesIgnoreLetterCase: the tokens refused with git, npm and the others, and the python
// rule, go by argv[0] in any letter case, since macOS finds GIT where git is.
func TestTokenRulesIgnoreLetterCase(t *testing.T) {
	for _, argv := range [][]string{
		{"GIT", "push"}, {"Git", "clone", "x"}, {"NPM", "install", "left-pad"}, {"Docker", "run", "x"},
		{"PYTHON3", "-m", "pip", "list"}, {"Python3", "-mpip"},
	} {
		if NeverRun(argv) == "" {
			t.Errorf("%q is allowed", argv)
		}
	}
	for _, argv := range [][]string{{"GIT", "status"}, {"PYTHON3", "-c", "pass"}} {
		if why := NeverRun(argv); why != "" {
			t.Errorf("%q is refused: %s", argv, why)
		}
	}
}
