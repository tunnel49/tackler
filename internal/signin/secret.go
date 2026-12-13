package signin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// errNotSetUp is a sign-in secret without a version: Secret Manager's 404.
var errNotSetUp = errors.New("the sign-in App isn't set up")

// errUnreadable is a sign-in secret that isn't the App's client ID and secret. It never
// carries anything of the secret's value.
var errUnreadable = errors.New("the sign-in secret can't be read: it isn't JSON with a client_id and a client_secret")

// app is the sign-in App's client ID and secret.
type app struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// readApp reads the latest version of the sign-in secret from Secret Manager, as the
// service's own Google identity (a token from the metadata server).
func (s *Service) readApp(ctx context.Context) (app, error) {
	token, err := s.googleToken(ctx)
	if err != nil {
		return app{}, err
	}
	data, err := s.accessSecret(ctx, token)
	if err != nil {
		return app{}, err
	}
	var a app
	if json.Unmarshal(data, &a) != nil || a.ClientID == "" || a.ClientSecret == "" {
		return app{}, errUnreadable
	}
	return a, nil
}

// googleToken is an access token for the service's own Google identity, from the metadata
// server.
func (s *Service) googleToken(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.cfg.MetadataURL+"/computeMetadata/v1/instance/service-accounts/default/token", nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Metadata-Flavor", "Google")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("The service's Google token couldn't be got: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		answer, _ := io.ReadAll(limited(resp))
		return "", fmt.Errorf("The service's Google token couldn't be got: %d %s", resp.StatusCode, strings.TrimSpace(string(answer)))
	}
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(limited(resp)).Decode(&token); err != nil {
		return "", err
	}
	return token.AccessToken, nil
}

// accessSecret is the data of the sign-in secret's latest version, read with token.
func (s *Service) accessSecret(ctx context.Context, token string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", s.cfg.SecretManagerURL+"/v1/"+s.secret+"/versions/latest:access", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Secret Manager couldn't be reached: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var answer struct {
			Error struct {
				Status, Message string
			}
		}
		json.NewDecoder(limited(resp)).Decode(&answer)
		if resp.StatusCode == http.StatusNotFound {
			return nil, fmt.Errorf("%w: %s: %s", errNotSetUp, answer.Error.Status, answer.Error.Message)
		}
		return nil, fmt.Errorf("Secret Manager refused to give the sign-in secret: %d %s: %s",
			resp.StatusCode, answer.Error.Status, answer.Error.Message)
	}
	var version struct {
		Payload struct {
			Data []byte `json:"data"`
		} `json:"payload"`
	}
	if err := json.NewDecoder(limited(resp)).Decode(&version); err != nil {
		return nil, err
	}
	return version.Payload.Data, nil
}
