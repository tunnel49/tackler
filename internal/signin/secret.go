package signin

import (
	"encoding/json"
	"net/http"
)

// app is the sign-in App's client ID and secret.
type app struct {
	ClientID     string `json:"client_id"`
	ClientSecret string `json:"client_secret"`
}

// readApp reads the latest version of the sign-in secret from Secret Manager, as the
// service's own Google identity (a token from the metadata server).
func (s *Service) readApp() (app, error) {
	req, err := http.NewRequest("GET", s.cfg.MetadataURL+"/computeMetadata/v1/instance/service-accounts/default/token", nil)
	if err != nil {
		return app{}, err
	}
	req.Header.Set("Metadata-Flavor", "Google")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return app{}, err
	}
	defer resp.Body.Close()
	var token struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return app{}, err
	}
	req, err = http.NewRequest("GET", s.cfg.SecretManagerURL+"/v1/"+s.secret+"/versions/latest:access", nil)
	if err != nil {
		return app{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token.AccessToken)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		return app{}, err
	}
	defer resp.Body.Close()
	var version struct {
		Payload struct {
			Data []byte `json:"data"`
		} `json:"payload"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&version); err != nil {
		return app{}, err
	}
	var a app
	err = json.Unmarshal(version.Payload.Data, &a)
	return a, err
}
