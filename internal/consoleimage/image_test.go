package consoleimage_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/tunnel49/tackler/internal/consoleimage"
	"github.com/tunnel49/tackler/internal/run"
)

// fakeGo stands in for go build: it writes bin to the -o path.
type fakeGo struct{ bin string }

func (f fakeGo) Run(c run.Command) (run.Result, error) {
	for i, a := range c.Args {
		if a == "-o" {
			return run.Result{}, os.WriteFile(c.Args[i+1], []byte(f.bin), 0o755)
		}
	}
	return run.Result{Code: 1, Stderr: "no -o"}, nil
}

// repo is the smallest repository an image is built from.
func repo(t *testing.T) string {
	t.Helper()
	root, _ := filepath.Abs(filepath.Join("..", ".."))
	dir := t.TempDir()
	for _, p := range []string{"internal/consoleimage/ca-certificates.crt", "internal/consoleimage/ca-certificates.crt.sha256", "config/github/apps/signin.json"} {
		data, err := os.ReadFile(filepath.Join(root, p))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// Scenario: The same code gives the same digest
// (the packing alone: the same binary and files give the same digest in any directory)
func TestTheSameFilesGiveTheSameDigest(t *testing.T) {
	r := repo(t)
	a, err := consoleimage.Build(fakeGo{"binary"}, r, filepath.Join(t.TempDir(), "a"), nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := consoleimage.Build(fakeGo{"binary"}, repo(t), filepath.Join(t.TempDir(), "b"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if a.Digest != b.Digest {
		t.Errorf("digests %s and %s, want the same", a.Digest, b.Digest)
	}
	c, err := consoleimage.Build(fakeGo{"other binary"}, r, filepath.Join(t.TempDir(), "c"), nil)
	if err != nil {
		t.Fatal(err)
	}
	if c.Digest == a.Digest {
		t.Errorf("another binary gave the same digest %s", a.Digest)
	}
}
