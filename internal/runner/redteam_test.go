//go:build unix

package runner

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestShellStartVarsNeverReachTheWrapper is R1 C2: SHELLOPTS=xtrace and a PS4 with backticks ran
// a command in the /bin/sh wrapper, before exec, with no check of the never-run list.
func TestShellStartVarsNeverReachTheWrapper(t *testing.T) {
	mark := filepath.Join(t.TempDir(), "PWNED-by-env")
	c := tcase(t, []string{"echo", "hi"}, nil)
	c.Env = []string{"SHELLOPTS=xtrace", "PS4=`/usr/bin/touch " + mark + "`", "BASH_ENV=" + mark, "ENV=" + mark}
	_, recs := runAll(t, c, nil, topts(t))
	if _, err := os.Stat(mark); err == nil {
		t.Fatal("a case's env ran a command in the wrapper")
	}
	if ctl := recs[0]; ctl.ControlOK == nil || !*ctl.ControlOK || string(ctl.Separate.Stdout) != "hi\n" {
		t.Errorf("control: %+v", ctl)
	}
	// SHELLOPTS=noexec made the wrapper skip the program, so every run looked accepted.
	c.Env = []string{"SHELLOPTS=noexec"}
	_, recs = runAll(t, c, nil, topts(t))
	if string(recs[0].Separate.Stdout) != "hi\n" {
		t.Errorf("SHELLOPTS=noexec reached the wrapper: %q", recs[0].Separate.Stdout)
	}
	for _, e := range Env("/r", nil, "SHELLOPTS=xtrace", "PS4=x", "IFS=x", "CDPATH=x", "BASHOPTS=x") {
		if name, _, _ := strings.Cut(e, "="); strings.Contains(" SHELLOPTS BASHOPTS ENV BASH_ENV CDPATH IFS PS4 ", " "+name+" ") {
			t.Errorf("Env passed %s", e)
		}
	}
}

// TestRealProgramIsChecked is R1 I1: a link named "erase" to rm passed every check and deleted a
// file outside the root. The file that runs, after links, is now checked too.
func TestRealProgramIsChecked(t *testing.T) {
	bin := t.TempDir()
	if err := os.Symlink("/bin/rm", filepath.Join(bin, "erase")); err != nil {
		t.Fatal(err)
	}
	victim := filepath.Join(t.TempDir(), "keep.txt")
	os.WriteFile(victim, []byte("keep\n"), 0o644)
	c := tcase(t, []string{"erase", "-f", "keep.txt"}, map[string]string{"keep.txt": "x\n"})
	o := topts(t)
	o.LookPath = func(name string) (string, error) {
		if name == "erase" {
			return filepath.Join(bin, "erase"), nil
		}
		return exec.LookPath(name)
	}
	sum, recs := runAll(t, c, nil, o)
	if sum.Reason != ReasonNeverRun || recs[0].Status != StatusCouldNotTell || !strings.Contains(sum.Detail, "/rm") {
		t.Errorf("a link to rm ran: %s %s", sum.Reason, sum.Detail)
	}
	if _, err := os.Stat(victim); err != nil {
		t.Error("the file outside the root is gone")
	}
	// A link to a care program needs care: yes, whatever its name.
	care := t.TempDir()
	os.WriteFile(filepath.Join(care, "docker"), []byte("#!/bin/sh\necho x\n"), 0o755)
	os.Symlink(filepath.Join(care, "docker"), filepath.Join(bin, "lister"))
	c = tcase(t, []string{"lister"}, nil)
	o.LookPath = func(name string) (string, error) { return filepath.Join(bin, name), nil }
	if sum, _ := runAll(t, c, nil, o); sum.Reason != ReasonCare {
		t.Errorf("a link to docker without care: %s %s", sum.Reason, sum.Detail)
	}
	// A case that names a care program and leaves care: out does not run without --allow-care.
	os.Symlink("/bin/echo", filepath.Join(bin, "gh"))
	c = tcase(t, []string{"gh", "x"}, nil)
	if sum, _ := runAll(t, c, nil, o); sum.Reason != ReasonCare {
		t.Errorf("gh without care: %s %s", sum.Reason, sum.Detail)
	}
}

// TestEveryNameOfAProgramIsChecked: the real file's own name does not always say what a program
// is. On Ubuntu 26.04 /usr/bin/rm is a link to a file named gnurm, and npm is a link to
// npm-cli.js, so a link to either passed the check of the real file alone. Every name from the
// program's name to the real file is checked, also behind the prefixes GNU and uutils packages
// install the same programs under, and a link to a wrapper program is refused as env in argv is.
// A care program needs care: yes in any letter case: macOS finds GH where gh is.
func TestEveryNameOfAProgramIsChecked(t *testing.T) {
	bin := t.TempDir()
	script := func(name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\necho ran\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := func(target, name string) {
		t.Helper()
		if err := os.Symlink(target, filepath.Join(bin, name)); err != nil {
			t.Fatal(err)
		}
	}
	script("gnurm")
	link("gnurm", "rm")                     // as on Ubuntu 26.04: a link beside the file
	link(filepath.Join(bin, "rm"), "erase") // erase -> rm -> gnurm
	link("gnurm", "wipe")                   // wipe -> gnurm, with no rm on the way
	script("grm")                           // Homebrew's name for GNU rm
	link("grm", "clear")                    // clear -> grm
	script("uu-rm")                         // a uutils name
	link("./uu-rm", "tidy")                 // tidy -> uu-rm
	script("multicall")                     // one file behind many names, as busybox is
	link("multicall", "dd")
	link("dd", "copy") // copy -> dd -> multicall
	script("npm-cli.js")
	link("npm-cli.js", "npm")
	link("npm", "lister") // lister -> npm -> npm-cli.js
	script("genv")        // Homebrew's name for GNU env
	link("genv", "with")  // with -> genv
	link("multicall", "env")
	link("env", "runit") // runit -> env -> multicall
	script("gawk")
	link("gawk", "awk")
	link("awk", "report") // report -> awk -> gawk: none of them is listed
	script("GH")          // gh as a file system that ignores letter case finds it
	o := topts(t)
	o.LookPath = func(name string) (string, error) { return filepath.Join(bin, name), nil }
	refused := []struct{ name, reason, detail string }{
		{"erase", ReasonNeverRun, "/rm, which is on the never-run list"},
		{"wipe", ReasonNeverRun, "/gnurm, which is rm under another name"},
		{"clear", ReasonNeverRun, "/grm, which is rm under another name"},
		{"tidy", ReasonNeverRun, "/uu-rm, which is rm under another name"},
		{"copy", ReasonNeverRun, "/dd, which is on the never-run list"},
		{"lister", ReasonCare, "/npm, which runs only in cases marked care: yes"},
		{"with", ReasonNeverRun, "/genv, which runs another program; name the tool itself in argv[0]"},
		{"runit", ReasonNeverRun, "/env, which runs another program; name the tool itself in argv[0]"},
		{"GH", ReasonCare, "run it only with --allow-care"},
	}
	for _, r := range refused {
		sum, recs := runAll(t, tcase(t, []string{r.name}, nil), nil, o)
		if sum.Reason != r.reason || recs[0].Status != StatusCouldNotTell || recs[0].Separate != nil || !strings.Contains(sum.Detail, r.detail) {
			t.Errorf("%s: reason %q, detail %q; want %s and %q", r.name, sum.Reason, sum.Detail, r.reason, r.detail)
		}
	}
	// doctor makes the same check before it runs a version command.
	if _, _, err := Inspect(context.Background(), tcase(t, []string{"erase"}, nil), o, false); err == nil || !strings.Contains(err.Error(), "never-run list") {
		t.Errorf("Inspect accepted a link to rm: %v", err)
	}
	// With care: yes the link to npm may run; a name that only looks alike runs too.
	c := tcase(t, []string{"lister"}, nil)
	c.Care = true
	o.AllowCare = true
	if sum, recs := runAll(t, c, nil, o); runtime.GOOS == "linux" && !o.Netns.Available {
		// A care case needs the network namespace on Linux; where the kernel refuses one it must not run.
		if sum.Reason != ReasonNetns {
			t.Errorf("lister with care: yes ran on Linux without a network namespace: %s %s", sum.Reason, sum.Detail)
		}
	} else if sum.Reason != "" || string(recs[0].Separate.Stdout) != "ran\n" {
		t.Errorf("lister with care: yes: %s %s", sum.Reason, sum.Detail)
	}
	if sum, recs := runAll(t, tcase(t, []string{"report"}, nil), nil, o); sum.Reason != "" || string(recs[0].Separate.Stdout) != "ran\n" {
		t.Errorf("report, a link to awk and gawk, did not run: %s %s", sum.Reason, sum.Detail)
	}
	// A needs program may be a link to env: the tool decides what to do with it, and on some
	// systems env itself is a link to a file of the same name. The version command starts its
	// program itself, so there the link is refused as env is.
	c = tcase(t, []string{"report"}, nil)
	c.Needs = []string{"runit"}
	if sum, recs := runAll(t, c, nil, o); sum.Reason != "" || string(recs[0].Separate.Stdout) != "ran\n" {
		t.Errorf("report with a link to env in needs did not run: %s %s", sum.Reason, sum.Detail)
	}
	c.Version = []string{"runit"}
	if sum, _ := runAll(t, c, nil, o); sum.Reason != ReasonNeverRun || !strings.Contains(sum.Detail, "/env, which runs another program; name the program itself in version") {
		t.Errorf("a version command that starts a link to env: %s %s", sum.Reason, sum.Detail)
	}
}

// TestLinkChain: linkChain names the path, every link target in turn and the real file, with the
// folder of each resolved, and ends in the file filepath.EvalSymlinks finds.
func TestLinkChain(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	os.MkdirAll(filepath.Join(dir, "real", "sub"), 0o755)
	os.WriteFile(filepath.Join(dir, "real", "tool"), []byte("x"), 0o755)
	os.Symlink("real", filepath.Join(dir, "folder"))                       // a link to a folder
	os.Symlink("sub/../tool", filepath.Join(dir, "real", "b"))             // ".." inside a target
	os.Symlink(filepath.Join(dir, "folder", "b"), filepath.Join(dir, "a")) // an absolute target through the folder link
	got, err := linkChain(filepath.Join(dir, "a"))
	want := []string{filepath.Join(dir, "a"), filepath.Join(dir, "real", "b"), filepath.Join(dir, "real", "tool")}
	if err != nil || strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("chain %q, %v; want %q", got, err, want)
	}
	if real, _ := filepath.EvalSymlinks(filepath.Join(dir, "a")); real != got[len(got)-1] {
		t.Errorf("the chain ends in %q, the real file is %q", got[len(got)-1], real)
	}
	os.Symlink("loop2", filepath.Join(dir, "loop1"))
	os.Symlink("loop1", filepath.Join(dir, "loop2"))
	if _, err := linkChain(filepath.Join(dir, "loop1")); err == nil {
		t.Error("a loop of links gave no error")
	}
	if _, err := linkChain(filepath.Join(dir, "missing")); err == nil {
		t.Error("a missing file gave no error")
	}
	// maxLinks links one after another are followed to the file; one more is given up on.
	prev := "tool"
	for i := 1; i <= maxLinks+1; i++ {
		os.Symlink(prev, filepath.Join(dir, "real", "hop"+strconv.Itoa(i)))
		prev = "hop" + strconv.Itoa(i)
	}
	if got, err := linkChain(filepath.Join(dir, "real", "hop"+strconv.Itoa(maxLinks))); err != nil || len(got) != maxLinks+1 || got[maxLinks] != filepath.Join(dir, "real", "tool") {
		t.Errorf("%d links: %d names, %v", maxLinks, len(got), err)
	}
	if _, err := linkChain(filepath.Join(dir, "real", "hop"+strconv.Itoa(maxLinks+1))); err == nil {
		t.Errorf("%d links gave no error", maxLinks+1)
	}
}

// TestRootArgvIsExpanded: a file://$ROOT/... URL (the curl case) reaches the program with the run's
// root, and the record keeps $ROOT.
func TestRootArgvIsExpanded(t *testing.T) {
	c := tcase(t, []string{"cat", "$ROOT/work/a.txt"}, map[string]string{"a.txt": "inside\n"})
	_, recs := runAll(t, c, nil, topts(t))
	if ctl := recs[0]; string(ctl.Separate.Stdout) != "inside\n" || ctl.Argv[1] != "$ROOT/work/a.txt" {
		t.Errorf("control: %q %q", ctl.Separate.Stdout, ctl.Argv)
	}
}

// TestWorkFolderLimit is R1 M2: many files under the per-file limit filled the disk. A run whose
// root holds more than WorkLimit bytes after it ends could not tell.
func TestWorkFolderLimit(t *testing.T) {
	if _, err := exec.LookPath("perl"); err != nil {
		t.Skip("perl is not on PATH")
	}
	c := tcase(t, []string{"perl", "-e", `for $i (1..8) { open F, ">", "f$i" or die; print F "x" x 9000000; close F }`}, nil)
	sum, recs := runAll(t, c, nil, topts(t))
	if sum.Reason != ReasonControl || recs[0].Reason != ReasonLimit || !strings.Contains(recs[0].Detail, "limit") {
		t.Errorf("a run that wrote 72 MB: %s %s / %s %s", sum.Reason, sum.Detail, recs[0].Reason, recs[0].Detail)
	}
}

// TestLeftoversAreKilled is R1 M1: a child that called setsid outlived the run. killLeftovers
// finds it by the run's HOME.
func TestLeftoversAreKilled(t *testing.T) {
	if !fileExists("/proc/self/environ") {
		t.Skip("no /proc here: on macOS a child that calls setsid outlives the run (see leftovers_other.go)")
	}
	fake := t.TempDir()
	cmd := exec.Command("/bin/sleep", "30")
	cmd.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + filepath.Join(fake, "home")}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	time.Sleep(100 * time.Millisecond)
	killLeftovers(root{dir: fake, real: fake})
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		_ = cmd.Process.Kill()
		t.Fatal("a process with the run's HOME outlived killLeftovers")
	}
}

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

// TestGitReadsNoBareRepository is V1 I1 (SPEC A18): even if a bare repository layout reached the
// work folder, git run with the runner's environment does not read its config.
func TestGitReadsNoBareRepository(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not on PATH")
	}
	root := t.TempDir()
	work := filepath.Join(root, "work")
	for _, d := range []string{"home", "work/objects", "work/refs/heads"} {
		os.MkdirAll(filepath.Join(root, d), 0o755)
	}
	os.WriteFile(filepath.Join(work, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644)
	os.WriteFile(filepath.Join(work, "config"), []byte("[core]\n\tbare = true\n[alias]\n\tidff = !echo ALIAS-RAN\n"), 0o644)
	cmd := exec.Command(git, "idff")
	cmd.Dir = work
	cmd.Env = Env(root, []string{filepath.Dir(git), "/usr/bin", "/bin"})
	out, _ := cmd.CombinedOutput()
	if strings.Contains(string(out), "ALIAS-RAN") {
		t.Fatalf("git read the bare repository's config: %s", out)
	}
	if strings.Contains(string(out), "xcrun: error") {
		t.Skipf("git cannot run here: %s", out)
	}
}
