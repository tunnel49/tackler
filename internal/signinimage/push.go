package signinimage

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

func (p pusher) do(method, address string, body []byte, contentType string) (*http.Response, []byte, error) {
	req, err := http.NewRequest(method, address, bytes.NewReader(body))
	if err != nil {
		return nil, nil, err
	}
	req.SetBasicAuth("oauth2accesstoken", p.token)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := p.client.Do(req)
	if err != nil {
		return nil, nil, fmt.Errorf("the registry can't be reached: %v", err)
	}
	defer res.Body.Close()
	answer, _ := io.ReadAll(io.LimitReader(res.Body, 64<<10))
	return res, answer, nil
}

// refused is the registry's refusal of what, in its own words.
func refused(what string, res *http.Response, body []byte) error {
	text := strings.TrimSpace(string(body))
	if len(text) > 1000 {
		text = text[:1000] + "…"
	}
	return fmt.Errorf("the registry refused %s: %s %s", what, res.Status, text)
}

// blob uploads content as d, unless the repository holds it already.
func (p pusher) blob(d string, content []byte) error {
	res, body, err := p.do(http.MethodHead, p.base+"/blobs/"+d, nil, "")
	if err != nil {
		return err
	}
	switch res.StatusCode {
	case http.StatusOK:
		return nil
	case http.StatusNotFound:
	default:
		return refused("to say whether it holds blob "+d, res, body)
	}
	res, body, err = p.do(http.MethodPost, p.base+"/blobs/uploads/", nil, "")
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
	// The access token goes to the registry the plan names only.
	if base, _ := url.Parse(p.base); loc.Scheme != base.Scheme || loc.Host != base.Host {
		return fmt.Errorf("the registry gave an upload address on another host, %s, for blob %s; the access goes to %s only", loc.Host, d, base.Host)
	}
	q := loc.Query()
	q.Set("digest", d)
	loc.RawQuery = q.Encode()
	res, body, err = p.do(http.MethodPut, loc.String(), content, "application/octet-stream")
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusCreated {
		return refused("blob "+d, res, body)
	}
	return nil
}

// manifest puts the image manifest under its digest d.
func (p pusher) manifest(d, mediaType string, content []byte) error {
	res, body, err := p.do(http.MethodPut, p.base+"/manifests/"+d, content, mediaType)
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusCreated {
		return refused("the image manifest "+d, res, body)
	}
	return nil
}
