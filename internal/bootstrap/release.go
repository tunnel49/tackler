package bootstrap

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
)

// PinFile is where the pipeline's toolchain pins OpenTofu, relative to the clone (design.md
// Decision 3 of bootstrap-runs-stage-0: the one place the pin lives).
const PinFile = ".github/actions/install-toolchain/action.yaml"

// Pin is the pinned OpenTofu: its version and the SHA-256 of its linux/amd64 release archive.
type Pin struct{ Version, SHA256 string }

// Archive is the release archive's file name.
func (p Pin) Archive() string { return "tofu_" + p.Version + "_linux_amd64.tar.gz" }

var (
	pinVersion = regexp.MustCompile(`(?m)^\s*TOFU_VERSION:\s*"?([0-9][0-9A-Za-z.-]*)"?\s*(?:#.*)?$`)
	pinSHA     = regexp.MustCompile(`(?m)^\s*TOFU_SHA256:\s*"?([0-9a-f]{64})"?\s*(?:#.*)?$`)
)

// ParsePin reads TOFU_VERSION and TOFU_SHA256 from the install-toolchain action's text.
func ParsePin(text string) (Pin, error) {
	v := pinVersion.FindStringSubmatch(text)
	s := pinSHA.FindStringSubmatch(text)
	if v == nil || s == nil {
		return Pin{}, fmt.Errorf("no TOFU_VERSION and TOFU_SHA256 in %s", PinFile)
	}
	return Pin{Version: v[1], SHA256: s[1]}, nil
}

// InstallTofu makes work/bin/tofu the pinned release's tofu: the archive kept in work is used
// when it matches the pin, otherwise it is downloaded from <base>/v<version>/<archive> and
// checked before anything is extracted. A download that doesn't match is deleted.
func InstallTofu(p Pin, base, work string) (string, error) {
	kept := filepath.Join(work, "tofu-"+p.Version+".tar.gz")
	data, err := os.ReadFile(kept)
	if err != nil || sum(data) != p.SHA256 {
		url := base + "/v" + p.Version + "/" + p.Archive()
		if data, err = download(url); err != nil {
			return "", err
		}
		if sum(data) != p.SHA256 {
			os.Remove(kept)
			return "", fmt.Errorf("the OpenTofu release %s doesn't match its pinned SHA-256 (%s in %s); nothing was run", url, p.SHA256, PinFile)
		}
		if err := os.WriteFile(kept, data, 0o600); err != nil {
			return "", err
		}
	}
	bin := filepath.Join(work, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		return "", err
	}
	tofu := filepath.Join(bin, "tofu")
	if err := extractTofu(data, tofu); err != nil {
		return "", fmt.Errorf("extracting tofu from %s: %v", p.Archive(), err)
	}
	return tofu, nil
}

func sum(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

func download(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %v", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading %s: %s", url, resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %v", url, err)
	}
	return data, nil
}

// extractTofu writes the archive's tofu (at its root) to path, executable.
func extractTofu(archive []byte, path string) error {
	zr, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return err
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return errors.New("no tofu in the archive")
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg || filepath.Clean(h.Name) != "tofu" {
			continue
		}
		tmp := path + ".tmp"
		f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o700)
		if err != nil {
			return err
		}
		if _, err := io.Copy(f, tr); err != nil {
			f.Close()
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
		return os.Rename(tmp, path)
	}
}
