// Package planid seals what the Plan run leaves for Apply and checks a plan ID for Apply
// (openspec/specs/plan-id; the seal is called by internal/stage for openspec/specs/plan-run).
package planid

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// File is one sealed file: its path relative to the sealed directory, slash-separated, and
// its content.
type File struct {
	Path    string
	Content []byte
}

// Hash is the seal's hash: SHA-256 over one line per file, sorted by path,
// `<path>\x00<hex SHA-256 of the content>\n`, cut to its first 16 hex digits, each written as a
// letter (0 is a, f is p) so that a plan ID holds no digit after its run number.
func Hash(files []File) string {
	sorted := slices.SortedFunc(slices.Values(files), func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	var lines strings.Builder
	for _, f := range sorted {
		h := sha256.Sum256(f.Content)
		lines.WriteString(f.Path + "\x00" + hex.EncodeToString(h[:]) + "\n")
	}
	h := sha256.Sum256([]byte(lines.String()))
	return letters(hex.EncodeToString(h[:])[:16])
}

// letters writes hex digits as the letters a to p.
func letters(hexDigits string) string {
	return strings.Map(func(r rune) rune {
		if r <= '9' {
			return 'a' + r - '0'
		}
		return 'k' + r - 'a'
	}, hexDigits)
}

// HashDir hashes every regular file under dir, as Hash does. Modes and times are not hashed.
func HashDir(dir string) (string, error) {
	files, err := readFiles(dir)
	if err != nil {
		return "", err
	}
	return Hash(files), nil
}

// readFiles reads the regular files under dir.
func readFiles(dir string) ([]File, error) {
	var files []File
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.Type().IsRegular() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		files = append(files, File{Path: filepath.ToSlash(rel), Content: data})
		return nil
	})
	return files, err
}
