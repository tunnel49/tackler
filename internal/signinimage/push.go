package signinimage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Push pushes the image in l to repository (<project>/<repository>/<image>) of the registry
// at registry (https://<host>), with token as the password of oauth2accesstoken (Artifact
// Registry's form for an access token). Every blob and the manifest are addressed by digest,
// never by a tag (spec object-writes).
func Push(l Layout, registry, repository, token string) error {
	manifest, err := l.Blob(l.Digest)
	if err != nil {
		return err
	}
	var m struct {
		MediaType string `json:"mediaType"`
		Config    struct{ Digest string }
		Layers    []struct{ Digest string }
	}
	if err := json.Unmarshal(manifest, &m); err != nil {
		return fmt.Errorf("the built image's manifest is not JSON: %v", err)
	}
	p := pusher{base: strings.TrimSuffix(registry, "/") + "/v2/" + repository, token: token, client: &http.Client{Timeout: 2 * time.Minute}}
	digests := []string{m.Config.Digest}
	for _, layer := range m.Layers {
		digests = append(digests, layer.Digest)
	}
	for _, d := range digests {
		content, err := l.Blob(d)
		if err != nil {
			return err
		}
		if err := p.blob(d, content); err != nil {
			return err
		}
	}
	return p.manifest(l.Digest, m.MediaType, manifest)
}

// pusher writes to one repository of a registry.
type pusher struct {
	base, token string
	client      *http.Client
}

func (p pusher) do(method, address string, body []byte, contentType string) (*http.Response, error) {
	req, err := http.NewRequest(method, address, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth("oauth2accesstoken", p.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := p.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("the registry can't be reached: %v", err)
	}
	_, _ = io.Copy(io.Discard, res.Body)
	res.Body.Close()
	return res, nil
}

// blob uploads content as d, unless the repository holds it already.
func (p pusher) blob(d string, content []byte) error {
	res, err := p.do(http.MethodHead, p.base+"/blobs/"+d, nil, "")
	if err != nil {
		return err
	}
	if res.StatusCode == http.StatusOK {
		return nil
	}
	res, err = p.do(http.MethodPost, p.base+"/blobs/uploads/", nil, "")
	if err != nil {
		return err
	}
	loc, err := res.Location()
	if err != nil {
		return fmt.Errorf("the registry gave no upload address for blob %s", d)
	}
	q := loc.Query()
	q.Set("digest", d)
	loc.RawQuery = q.Encode()
	_, err = p.do(http.MethodPut, loc.String(), content, "application/octet-stream")
	return err
}

// manifest puts the image manifest under its digest d.
func (p pusher) manifest(d, mediaType string, content []byte) error {
	_, err := p.do(http.MethodPut, p.base+"/manifests/"+d, content, mediaType)
	return err
}
