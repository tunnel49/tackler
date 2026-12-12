package bootstrap_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: The pinned release is downloaded, checked and run (design.md Decision 3: the pin
// is read from the install-toolchain action).
func TestParsePinReadsVersionAndSHA256(t *testing.T) {
	text := "env:\n  GO_SHA256: " + strings.Repeat("b", 64) + "\n  TOFU_VERSION: \"1.13.11\"\n  TOFU_SHA256: " + strings.Repeat("a", 64) + "   # tofu_1.13.11_linux_amd64.tar.gz\n"
	p, err := bootstrap.ParsePin(text)
	if err != nil || p != (bootstrap.Pin{Version: "1.13.11", SHA256: strings.Repeat("a", 64)}) {
		t.Fatalf("%+v %v", p, err)
	}
	if p.Archive() != "tofu_1.13.11_linux_amd64.tar.gz" {
		t.Errorf("archive = %s", p.Archive())
	}
	if _, err := bootstrap.ParsePin("TOFU_VERSION: \"1.13.11\"\n"); err == nil {
		t.Errorf("no error without TOFU_SHA256")
	}
	if _, err := bootstrap.ParsePin("TOFU_SHA256: " + strings.Repeat("a", 64) + "\n"); err == nil {
		t.Errorf("no error without TOFU_VERSION")
	}
}

func archiveOf(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for name, content := range files {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o755, Size: int64(len(content)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write([]byte(content))
	}
	tw.Close()
	zw.Close()
	return buf.Bytes()
}

func hexSHA(data []byte) string {
	s := sha256.Sum256(data)
	return hex.EncodeToString(s[:])
}

type releases struct {
	srv  *httptest.Server
	mu   sync.Mutex
	gets []string
}

func serveRelease(t *testing.T, path string, data []byte) *releases {
	r := &releases{}
	r.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		r.gets = append(r.gets, req.URL.Path)
		r.mu.Unlock()
		if req.URL.Path != path {
			http.NotFound(w, req)
			return
		}
		w.Write(data)
	}))
	t.Cleanup(r.srv.Close)
	return r
}

// Scenario: The pinned release is downloaded, checked and run (Decision 3: download, check,
// keep the archive, extract tofu into bin/).
func TestInstallTofuDownloadsChecksAndExtracts(t *testing.T) {
	archive := archiveOf(t, map[string]string{"tofu": "#!/bin/sh\n", "LICENSE": "x"})
	pin := bootstrap.Pin{Version: "1.2.3", SHA256: hexSHA(archive)}
	rel := serveRelease(t, "/v1.2.3/tofu_1.2.3_linux_amd64.tar.gz", archive)
	work := t.TempDir()
	tofu, err := bootstrap.InstallTofu(pin, rel.srv.URL, work)
	if err != nil {
		t.Fatal(err)
	}
	if tofu != filepath.Join(work, "bin", "tofu") {
		t.Errorf("tofu = %s", tofu)
	}
	if fi, err := os.Stat(tofu); err != nil || fi.Mode()&0o100 == 0 {
		t.Errorf("tofu not executable: %v", err)
	}
	if _, err := os.Stat(filepath.Join(work, "bin", "LICENSE")); err == nil {
		t.Errorf("extracted more than tofu")
	}
	if data, err := os.ReadFile(filepath.Join(work, "tofu-1.2.3.tar.gz")); err != nil || !bytes.Equal(data, archive) {
		t.Errorf("the checked archive is not kept: %v", err)
	}
	// Kept and matching: not downloaded again, extracted again.
	os.Remove(tofu)
	if _, err := bootstrap.InstallTofu(pin, rel.srv.URL, work); err != nil {
		t.Fatal(err)
	}
	if len(rel.gets) != 1 {
		t.Errorf("downloads = %v, want one", rel.gets)
	}
	if _, err := os.Stat(tofu); err != nil {
		t.Errorf("tofu not extracted again: %v", err)
	}
	// Kept but not matching: downloaded again.
	os.WriteFile(filepath.Join(work, "tofu-1.2.3.tar.gz"), []byte("changed"), 0o600)
	if _, err := bootstrap.InstallTofu(pin, rel.srv.URL, work); err != nil {
		t.Fatal(err)
	}
	if len(rel.gets) != 2 {
		t.Errorf("downloads = %v, want two", rel.gets)
	}
}

// Scenario: A release that doesn't match its pin stops it.
func TestInstallTofuRefusesAMismatch(t *testing.T) {
	archive := archiveOf(t, map[string]string{"tofu": "#!/bin/sh\n"})
	pin := bootstrap.Pin{Version: "1.2.3", SHA256: strings.Repeat("0", 64)}
	rel := serveRelease(t, "/v1.2.3/tofu_1.2.3_linux_amd64.tar.gz", archive)
	work := t.TempDir()
	_, err := bootstrap.InstallTofu(pin, rel.srv.URL, work)
	if err == nil || !strings.Contains(err.Error(), "doesn't match its pinned SHA-256") {
		t.Fatalf("err = %v", err)
	}
	for _, p := range []string{"tofu-1.2.3.tar.gz", "bin/tofu"} {
		if _, err := os.Stat(filepath.Join(work, p)); err == nil {
			t.Errorf("%s is left", p)
		}
	}
}

// A release that can't be downloaded stops it, naming the URL.
func TestInstallTofuDownloadFailure(t *testing.T) {
	rel := serveRelease(t, "/elsewhere", nil)
	_, err := bootstrap.InstallTofu(bootstrap.Pin{Version: "1.2.3", SHA256: strings.Repeat("0", 64)}, rel.srv.URL, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), rel.srv.URL+"/v1.2.3/tofu_1.2.3_linux_amd64.tar.gz") {
		t.Fatalf("err = %v", err)
	}
}
