package signin

// The sign-in App's setup page, on the service's own origin (openspec change signin-setup-page).

import (
	"encoding/json"
	"errors"
	"fmt"
)

// readManifest is the sign-in App's manifest in value, SIGNIN_MANIFEST, or an error when it
// isn't a JSON object or isn't the App of the service at address: its callback_urls must be
// exactly [address/callback].
func readManifest(value, address string) (map[string]any, error) {
	var manifest map[string]any
	if json.Unmarshal([]byte(value), &manifest) != nil || manifest == nil {
		return nil, errors.New("SIGNIN_MANIFEST isn't a JSON object")
	}
	callback := address + "/callback"
	if urls, ok := manifest["callback_urls"].([]any); !ok || len(urls) != 1 || urls[0] != callback {
		return nil, fmt.Errorf("SIGNIN_MANIFEST isn't this service's sign-in App: its callback_urls must be exactly [%q]", callback)
	}
	return manifest, nil
}
