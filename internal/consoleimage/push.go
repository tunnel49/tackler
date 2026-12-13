package consoleimage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// referenceForm is an image reference by digest: <host>/<name>@sha256:<hex>.
var referenceForm = regexp.MustCompile(`^([a-z0-9.-]+(?::[0-9]+)?)/([a-z0-9._/-]+)@(sha256:[0-9a-f]{64})$`)

// Push pushes the image in the OCI layout at dir to reference (<host>/<name>@<digest>), which
// must name the layout's own digest, with token as the registry's password for
// oauth2accesstoken (Artifact Registry's form for an access token). Every blob and the manifest
// are addressed by digest, never by a tag: the push creates content that can't change
// (spec object-writes). base replaces https://<host> when not empty (tests).
func Push(dir, reference, token, base string) error {
	m := referenceForm.FindStringSubmatch(reference)
	if m == nil {
		return fmt.Errorf("%q is not an image reference by digest (<host>/<name>@sha256:<hex>)", reference)
	}
	host, name, want := m[1], m[2], m[3]
	if base == "" {
		base = "https://" + host
	}
	index, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		return fmt.Errorf("the built image can't be read: %v", err)
	}
	var ix struct {
		Manifests []struct {
			Digest string `json:"digest"`
		} `json:"manifests"`
	}
	if err := json.Unmarshal(index, &ix); err != nil || len(ix.Manifests) != 1 {
		return fmt.Errorf("the built image's index.json holds no single image")
	}
	if got := ix.Manifests[0].Digest; got != want {
		return fmt.Errorf("the built image is %s, but the plan names %s: the image built here is not the approved one", got, want)
	}
	blob := func(d string) ([]byte, error) {
		return os.ReadFile(filepath.Join(dir, "blobs", "sha256", strings.TrimPrefix(d, "sha256:")))
	}
	manifest, err := blob(want)
	if err != nil {
		return fmt.Errorf("the built image's manifest can't be read: %v", err)
	}
	var mf struct {
		MediaType string `json:"mediaType"`
		Config    struct{ Digest string }
		Layers    []struct{ Digest string }
	}
	if err := json.Unmarshal(manifest, &mf); err != nil {
		return fmt.Errorf("the built image's manifest is not JSON: %v", err)
	}
	r := registry{base: strings.TrimSuffix(base, "/"), name: name, token: token, client: &http.Client{Timeout: 2 * time.Minute}}
	digests := []string{mf.Config.Digest}
	for _, l := range mf.Layers {
		digests = append(digests, l.Digest)
	}
	for _, d := range digests {
		content, err := blob(d)
		if err != nil {
			return fmt.Errorf("blob %s of the built image can't be read: %v", d, err)
		}
		if err := r.blob(d, content); err != nil {
			return err
		}
	}
	return r.manifest(want, mf.MediaType, manifest)
}

// registry is one repository of a registry.
type registry struct {
	base, name, token string
	client            *http.Client
}

func (r registry) do(method, address string, body []byte, contentType string) (*http.Response, []byte, error) {
	req, err := http.NewRequest(method, address, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.SetBasicAuth("oauth2accesstoken", r.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := r.client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("the registry can't be reached: %v", err)
	}
	defer res.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res, answer, nil
}

// refused is the registry's refusal, in its own words.
func refused(what string, res *http.Response, body []byte) error {
	text := strings.TrimSpace(string(body))
	if len(text) > 500 {
		text = text[:500] + "…"
	}
	return fmt.Errorf("the registry refused %s: %s %s", what, res.Status, text)
}

// blob uploads content as d, unless the repository holds it already.
func (r registry) blob(d string, content []byte) error {
	res, body, err := r.do(http.MethodHead, r.base+"/v2/"+r.name+"/blobs/"+d, nil, "")
	if err != nil {
		return err
	}
	if res.StatusCode == http.StatusOK {
		return nil
	}
	if res.StatusCode != http.StatusNotFound {
		return refused("to say whether it holds blob "+d, res, body)
	}
	res, body, err = r.do(http.MethodPost, r.base+"/v2/"+r.name+"/blobs/uploads/", nil, "")
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusAccepted {
		return refused("to start the upload of blob "+d, res, body)
	}
	loc, err := res.Location()
	if err != nil {
		return fmt.Errorf("the registry gave no upload address for blob %s", d)
	}
	q := loc.Query()
	q.Set("digest", d)
	loc.RawQuery = q.Encode()
	if !strings.HasPrefix(loc.String(), r.base) {
		// The upload must stay on the registry the token is meant for.
		base, _ := url.Parse(r.base)
		if loc.Host != base.Host {
			return fmt.Errorf("the registry sent the upload of blob %s to another host, %s", d, loc.Host)
		}
	}
	res, body, err = r.do(http.MethodPut, loc.String(), content, "application/octet-stream")
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusCreated {
		return refused("blob "+d, res, body)
	}
	return nil
}

// manifest puts the image manifest under its digest d.
func (r registry) manifest(d, mediaType string, content []byte) error {
	res, body, err := r.do(http.MethodPut, r.base+"/v2/"+r.name+"/manifests/"+d, content, mediaType)
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusCreated {
		return refused("the image manifest "+d, res, body)
	}
	return nil
}
