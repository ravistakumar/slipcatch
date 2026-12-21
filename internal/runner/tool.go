package runner

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// A Program is one program of a case, resolved on this process's PATH once.
type Program struct {
	Name   string   `json:"name"`
	Path   string   `json:"path"`   // absolute, as found on PATH
	Real   string   `json:"real"`   // Path with links resolved
	SHA256 string   `json:"sha256"` // of the file at Real
	Links  []string `json:"links"`  // every file name from Path to Real: Path, each link's target in turn, Real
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
	links, err := linkChain(abs)
	if err != nil {
		return Program{Name: name}, err
	}
	if links[len(links)-1] != real {
		links = append(links, real)
	}
	sum, err := fileSHA256(real)
	if err != nil {
		return Program{Name: name}, err
	}
	return Program{Name: name, Path: abs, Real: real, SHA256: sum, Links: links}, nil
}

// maxLinks is how many links linkChain follows before it gives up: Linux follows 40, macOS 32.
const maxLinks = 40

// linkChain returns every file name on the way from path to the file it stands for: path itself,
// then the target of each symbolic link in turn, the last of which is the real file. The folder of
// each name is resolved first, so that only the last element of a name can be a link. The real
// file's own name does not always say what the program is: on Ubuntu 26.04 /usr/bin/rm is a link
// to gnurm, and npm is a link to npm-cli.js.
func linkChain(path string) ([]string, error) {
	var chain []string
	// One more name than links: the last name is the file itself.
	for range maxLinks + 1 {
		dir, base := filepath.Split(path)
		if base == "" || base == "." || base == ".." {
			// Not a file's name: the whole of it is a folder, which is no program.
			real, err := filepath.EvalSymlinks(path)
			if err != nil {
				return nil, err
			}
			return append(chain, real), nil
		}
		if dir = strings.TrimRight(dir, string(filepath.Separator)); dir == "" {
			dir = string(filepath.Separator)
		}
		// EvalSymlinks walks dir as the system does, also where ".." follows a link.
		dir, err := filepath.EvalSymlinks(dir)
		if err != nil {
			return nil, err
		}
		path = filepath.Join(dir, base)
		chain = append(chain, path)
		info, err := os.Lstat(path)
		if err != nil {
			return nil, err
		}
		if info.Mode()&os.ModeSymlink == 0 {
			return chain, nil
		}
		target, err := os.Readlink(path)
		if err != nil {
			return nil, err
		}
		if filepath.IsAbs(target) {
			path = target
		} else {
			path = dir + string(filepath.Separator) + target
		}
	}
	return nil, fmt.Errorf("%s: more than %d links one after another", path, maxLinks)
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
