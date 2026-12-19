package runner

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// A Program is one program of a case, resolved on this process's PATH once.
type Program struct {
	Name   string `json:"name"`
	Path   string `json:"path"`   // absolute, as found on PATH
	Real   string `json:"real"`   // Path with links resolved
	SHA256 string `json:"sha256"` // of the file at Real
}

// ErrNotFound marks a program that is not on PATH.
var ErrNotFound = fmt.Errorf("not found on PATH")

// Resolve finds name with lookPath, makes the path absolute, and hashes the binary.
func Resolve(name string, lookPath func(string) (string, error)) (Program, error) {
	p, err := lookPath(name)
	if err != nil || p == "" {
		return Program{Name: name}, fmt.Errorf("%s is %w", name, ErrNotFound)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return Program{Name: name}, err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return Program{Name: name}, err
	}
	sum, err := fileSHA256(real)
	if err != nil {
		return Program{Name: name}, err
	}
	return Program{Name: name, Path: abs, Real: real, SHA256: sum}, nil
}

// lookIn returns the first executable plain file named name in the folders dirs, as a shell's
// PATH search finds it, or "".
func lookIn(dirs []string, name string) string {
	for _, d := range dirs {
		p := filepath.Join(d, name)
		info, err := os.Stat(p)
		if err == nil && info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
			return p
		}
	}
	return ""
}

func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return "sha256:" + hex.EncodeToString(h.Sum(nil)), nil
}

// BytesSHA256 returns "sha256:" and the hex SHA-256 of b.
func BytesSHA256(b []byte) string {
	h := sha256.Sum256(b)
	return "sha256:" + hex.EncodeToString(h[:])
}
