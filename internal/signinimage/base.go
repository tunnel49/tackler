package signinimage

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// baseFile names the base image, in the repository: <registry>/<repository>@<digest>.
const baseFile = "internal/signinimage/base-image"

// pinned is a base image named by digest: registry, repository, digest.
var pinned = regexp.MustCompile(`^([^/@:]+(?::[0-9]+)?)/([a-z0-9._/-]+)@(sha256:[0-9a-f]{64})$`)

// base is the base image's parts: its manifest, configuration and layers, by digest.
type base struct {
	manifest []byte
	config   []byte
	layers   [][]byte
	parsed   struct {
		Config descriptorOf   `json:"config"`
		Layers []descriptorOf `json:"layers"`
	}
}

type descriptorOf struct {
	MediaType string `json:"mediaType"`
	Digest    string `json:"digest"`
	Size      int64  `json:"size"`
}

// readBase reads the base image the repository at repo names, from registry if not "" (else
// from https://<its registry>).
func readBase(repo, registry string) (*base, error) {
	data, err := os.ReadFile(filepath.Join(repo, filepath.FromSlash(baseFile)))
	if err != nil {
		return nil, fmt.Errorf("can't read the base image's name: %v", err)
	}
	ref := strings.TrimSpace(string(data))
	m := pinned.FindStringSubmatch(ref)
	if m == nil {
		return nil, fmt.Errorf("%s names the base image %s; it must be named by digest: <registry>/<repository>@sha256:<64 hexadecimal digits>", baseFile, ref)
	}
	host, repository, dgst := m[1], m[2], m[3]
	if registry == "" {
		registry = "https://" + host
	}
	p := &puller{registry: registry, repository: repository}
	var b base
	if b.manifest, err = p.get("manifests", dgst); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(b.manifest, &b.parsed); err != nil {
		return nil, fmt.Errorf("the base image's manifest %s can't be read: %v", dgst, err)
	}
	if b.config, err = p.get("blobs", b.parsed.Config.Digest); err != nil {
		return nil, err
	}
	for _, l := range b.parsed.Layers {
		layer, err := p.get("blobs", l.Digest)
		if err != nil {
			return nil, err
		}
		b.layers = append(b.layers, layer)
	}
	return &b, nil
}

// puller reads one repository of a registry, anonymously: with the registry's anonymous
// bearer token when it asks for one.
type puller struct {
	registry, repository, token string
}

var challengeParam = regexp.MustCompile(`(\w+)="([^"]*)"`)

// get reads the manifest or blob (kind) of digest reference, checked against it.
func (p *puller) get(kind, reference string) ([]byte, error) {
	u := p.registry + "/v2/" + p.repository + "/" + kind + "/" + reference
	body, status, challenge, err := p.do(u)
	if err == nil && status == http.StatusUnauthorized && strings.HasPrefix(challenge, "Bearer ") {
		if err = p.anonymousToken(challenge); err == nil {
			body, status, _, err = p.do(u)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("can't read %s of the base image: %v", reference, err)
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("the base image's registry answered %d for %s: %s", status, reference, strings.TrimSpace(string(body)))
	}
	if got := digest(body); got != reference {
		return nil, fmt.Errorf("the base image's registry served %s for %s, which doesn't match it", got, reference)
	}
	return body, nil
}

func (p *puller) do(u string) ([]byte, int, string, error) {
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, "", err
	}
	req.Header.Set("Accept", manifestType)
	if p.token != "" {
		req.Header.Set("Authorization", "Bearer "+p.token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, "", err
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	return body, res.StatusCode, res.Header.Get("WWW-Authenticate"), err
}

// anonymousToken gets the token the challenge's realm hands out for its service and scope.
func (p *puller) anonymousToken(challenge string) error {
	params := map[string]string{}
	for _, m := range challengeParam.FindAllStringSubmatch(challenge, -1) {
		params[m[1]] = m[2]
	}
	q := url.Values{}
	for _, k := range []string{"service", "scope"} {
		if params[k] != "" {
			q.Set(k, params[k])
		}
	}
	body, status, _, err := p.do(params["realm"] + "?" + q.Encode())
	if err != nil {
		return err
	}
	if status != http.StatusOK {
		return fmt.Errorf("its token endpoint answered %d: %s", status, strings.TrimSpace(string(body)))
	}
	var tok struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}
	if err := json.Unmarshal(body, &tok); err != nil {
		return fmt.Errorf("its token endpoint's answer can't be read: %v", err)
	}
	p.token = tok.Token
	if p.token == "" {
		p.token = tok.AccessToken
	}
	return nil
}
