// Adapted from throwline internal/replay/script.go (Apache-2.0, same owner): the fresh root with
// work/, home/ and tmp/, and its removal even when a run took away permissions inside it.

package runner

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// A root is the throwaway folder of one run: work/ (the working folder, a copy of the case's
// fixture), home/ (HOME) and tmp/ (TMPDIR).
type root struct {
	dir  string
	real string // dir with links resolved, as a tool may print it
}

func (r root) work() string { return filepath.Join(r.dir, "work") }
func (r root) home() string { return filepath.Join(r.dir, "home") }
func (r root) tmp() string  { return filepath.Join(r.dir, "tmp") }

// newRoot makes a fresh root under parent (the system temp folder when parent is "") and copies
// the fixture folder files (none when "") into work/.
func newRoot(parent, files string) (root, error) {
	dir, err := os.MkdirTemp(parent, "slipcatch-")
	if err != nil {
		return root{}, err
	}
	r := root{dir: dir, real: dir}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		r.real = real
	}
	for _, d := range []string{r.work(), r.home(), r.tmp()} {
		if err := os.Mkdir(d, 0o700); err != nil {
			r.remove()
			return root{}, err
		}
	}
	if files != "" {
		if err := copyTree(files, r.work()); err != nil {
			r.remove()
			return root{}, err
		}
	}
	return r, nil
}

// WorkLimit is the most bytes a run's root folder may hold after the run (SPEC A16); more makes
// the run could-not-tell. ulimit -f limits each file; this limits them all together.
const WorkLimit = 64 << 20

// size returns the bytes of the plain files under the root.
func (r root) size() int64 {
	var n int64
	_ = filepath.WalkDir(r.dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				n += info.Size()
			}
		}
		return nil
	})
	return n
}

// remove deletes the root even when a run took away the permissions of folders inside it.
func (r root) remove() {
	_ = filepath.WalkDir(r.dir, func(path string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() {
			_ = os.Chmod(path, 0o700)
		}
		return nil
	})
	_ = os.RemoveAll(r.dir)
}

// writeInWork replaces the file at the slash path rel inside work/ with data. The file must already
// be a plain file there, so that a slip can never write outside the copy.
func (r root) writeInWork(rel string, data []byte) error {
	p := filepath.Join(r.work(), filepath.FromSlash(rel))
	if inside, err := filepath.Rel(r.work(), p); err != nil || inside == ".." || strings.HasPrefix(inside, ".."+string(filepath.Separator)) {
		return fmt.Errorf("slip-file %q is outside work/", rel)
	}
	info, err := os.Lstat(p)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("slip-file %q is not a plain file", rel)
	}
	return os.WriteFile(p, data, info.Mode().Perm())
}

// scrub replaces the root folder in b with $ROOT, in both its given and its resolved form.
func (r root) scrub(b []byte) []byte {
	s := string(b)
	for _, d := range []string{r.real, r.dir} {
		if d != "" {
			s = strings.ReplaceAll(s, d, "$ROOT")
		}
	}
	return []byte(s)
}

// copyTree copies the folder src into the existing folder dst. It copies folders and plain files,
// keeps the permission bits, and refuses links and special files.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			if rel == "." {
				return nil
			}
			return os.Mkdir(target, info.Mode().Perm()|0o700)
		case info.Mode().IsRegular():
			return copyFile(p, target, info.Mode().Perm())
		default:
			return fmt.Errorf("the fixture holds %s, which is a link or a special file", filepath.ToSlash(rel))
		}
	})
}

func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm|0o600)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
