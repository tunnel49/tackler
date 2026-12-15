package signin

// Whether an App's private key is imported, from Cloud KMS (openspec change app-key-readiness,
// design.md Decision 1).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
)

// readAppKeys is APP_KEYS's value: each App of apps named with its key's tackler-role label, or
// an error naming APP_KEYS when it isn't a JSON object naming exactly those Apps.
func readAppKeys(value string, apps []map[string]any) (map[string]string, error) {
	var keys map[string]string
	if json.Unmarshal([]byte(value), &keys) != nil || keys == nil {
		return nil, errors.New("APP_KEYS isn't a JSON object of App names and key labels")
	}
	var names []string
	for _, m := range apps {
		name, _ := m["name"].(string)
		names = append(names, name)
		if keys[name] == "" {
			return nil, fmt.Errorf("APP_KEYS names no key label for the App %s", name)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(keys)) {
		if !slices.Contains(names, name) {
			return nil, fmt.Errorf("APP_KEYS names %s, which isn't an App of APP_MANIFESTS", name)
		}
	}
	return keys, nil
}

// keyImported says whether the one key on the key ring labelled tackler-role=label has an
// enabled version, asked with token (the service's own Google identity).
func (s *Service) keyImported(ctx context.Context, token, label string) (bool, error) {
	var keys struct {
		CryptoKeys []struct{ Name string } `json:"cryptoKeys"`
	}
	if err := s.kmsGet(ctx, token, s.keyring+"/cryptoKeys", url.Values{"filter": {"labels.tackler-role=" + label}}, &keys); err != nil {
		return false, err
	}
	if n := len(keys.CryptoKeys); n != 1 {
		return false, fmt.Errorf("%d keys labelled tackler-role=%s on the key ring %s, want 1", n, label, s.keyring)
	}
	var versions struct {
		Versions []struct{ Name string } `json:"cryptoKeyVersions"`
	}
	err := s.kmsGet(ctx, token, keys.CryptoKeys[0].Name+"/cryptoKeyVersions", url.Values{"filter": {"state=ENABLED"}, "pageSize": {"1"}}, &versions)
	return len(versions.Versions) > 0, err
}

// kmsGet reads Cloud KMS's answer for name with query into v; a failed answer is an error with
// Cloud KMS's status and message.
func (s *Service) kmsGet(ctx context.Context, token, name string, query url.Values, v any) error {
	req, err := http.NewRequestWithContext(ctx, "GET", s.cfg.CloudKMSURL+"/v1/"+name+"?"+query.Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("Cloud KMS couldn't be reached: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var answer struct {
			Error struct{ Status, Message string }
		}
		json.NewDecoder(limited(resp)).Decode(&answer)
		return fmt.Errorf("Cloud KMS answered %d %s: %s", resp.StatusCode, answer.Error.Status, answer.Error.Message)
	}
	return json.NewDecoder(limited(resp)).Decode(v)
}
