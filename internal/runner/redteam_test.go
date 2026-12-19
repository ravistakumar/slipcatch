//go:build unix

package runner

import (
	"os"
	"os/exec"
	"path/filepath"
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
