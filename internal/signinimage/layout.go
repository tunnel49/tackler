package signinimage

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var hexForm = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Layout is a built image in an OCI image layout, as Build leaves it.
type Layout struct {
	Dir    string
	Digest string // the manifest's digest
}

// OpenLayout opens the image digest in the OCI image layout dir, failing when the layout's
// index doesn't name it or its manifest isn't there.
func OpenLayout(dir, digest string) (Layout, error) {
	data, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		return Layout{}, fmt.Errorf("%s holds no OCI image layout: %v", dir, err)
	}
	var index struct {
		Manifests []struct {
			Digest string `json:"digest"`
		} `json:"manifests"`
	}
	if err := json.Unmarshal(data, &index); err != nil {
		return Layout{}, fmt.Errorf("%s/index.json is not an image index: %v", dir, err)
	}
	l := Layout{Dir: dir, Digest: digest}
	for _, m := range index.Manifests {
		if m.Digest == digest {
			if _, err := l.Blob(digest); err != nil {
				return Layout{}, err
			}
			return l, nil
		}
	}
	return Layout{}, fmt.Errorf("the layout %s doesn't hold the image %s", dir, digest)
}

// Blob is the content of blob d (a manifest, a configuration or a layer) in the layout.
func (l Layout) Blob(d string) ([]byte, error) {
	algorithm, hex, ok := strings.Cut(d, ":")
	if !ok || algorithm != "sha256" || !hexForm.MatchString(hex) {
		return nil, fmt.Errorf("%q is not a sha256 digest", d)
	}
	content, err := os.ReadFile(filepath.Join(l.Dir, "blobs", "sha256", hex))
	if err != nil {
		return nil, fmt.Errorf("the layout %s doesn't hold %s", l.Dir, d)
	}
	return content, nil
}
