package bootstrap

import (
	"fmt"
	"strings"

	"github.com/tunnel49/tackler/internal/stage"
)

// The TF_ENCRYPTION configurations of the new-organization run (design.md Decision 7 of
// bootstrap-runs-stage-0). Stage 0 enforces encryption and OpenTofu refuses the unencrypted
// method even as a fallback, so the local state is encrypted with a one-time passphrase.

const passphraseProvider = `key_provider "pbkdf2" "bootstrap" {
  passphrase = %q
}
method "aes_gcm" "bootstrap" {
  keys = key_provider.pbkdf2.bootstrap
}
`

// LocalEncryption encrypts state and plan with the passphrase, enforced (init, plan, apply).
func LocalEncryption(passphrase string) string {
	return fmt.Sprintf(passphraseProvider, passphrase) + `state {
  method   = method.aes_gcm.bootstrap
  enforced = true
}
plan {
  method   = method.aes_gcm.bootstrap
  enforced = true
}
`
}

// StageEncryption is cmd/stage's configuration with stage 0's state key: what Plan and Apply
// will read the moved state with, so the read-back uses it alone.
func StageEncryption(stateKey string) string { return stage.Encryption(stateKey) }

// MoveEncryption is cmd/stage's configuration, writing with the state key, plus the passphrase
// as the state's fallback, to read the local state once while moving it.
func MoveEncryption(passphrase, stateKey string) string {
	return withFallback(stateKey, fmt.Sprintf(passphraseProvider, passphrase), "bootstrap")
}

// mainProvider is main's encryption (internal/root.Encryption on main): the same key, under the
// name main.
const mainProvider = `key_provider "gcp_kms" "main" {
  kms_encryption_key = %q
  key_length         = 32
}
method "aes_gcm" "main" {
  keys = key_provider.gcp_kms.main
}
`

// TakeOverEncryption is cmd/stage's configuration, writing with the state key, plus main's
// encryption on the same key as the state's fallback, to read a state main wrote (design.md
// Decision 2 of cutover-takes-over-main).
func TakeOverEncryption(stateKey string) string {
	return withFallback(stateKey, fmt.Sprintf(mainProvider, stateKey), "main")
}

// withFallback is cmd/stage's configuration with the key provider and method of fallback added
// and the method named method as the state's fallback.
func withFallback(stateKey, fallback, method string) string {
	head, _, ok := strings.Cut(stage.Encryption(stateKey), "state {\n")
	if !ok {
		panic("stage.Encryption has no state block")
	}
	return head + fallback + `state {
  method   = method.aes_gcm.stage
  enforced = true
  fallback {
    method = method.aes_gcm.` + method + `
  }
}
plan {
  method   = method.aes_gcm.stage
  enforced = true
}
`
}
