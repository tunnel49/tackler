package bootstrap_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
	"github.com/tunnel49/tackler/internal/stage"
)

const testKey = "projects/t49-abc123/locations/europe-north1/keyRings/t49-ring00/cryptoKeys/t49-st0000"

// Scenario: The local state is encrypted with a passphrase only the operator can read
// (design.md Decision 7: the local phase).
func TestLocalEncryption(t *testing.T) {
	want := `key_provider "pbkdf2" "bootstrap" {
  passphrase = "0123456789abcdef0123456789abcdef"
}
method "aes_gcm" "bootstrap" {
  keys = key_provider.pbkdf2.bootstrap
}
state {
  method   = method.aes_gcm.bootstrap
  enforced = true
}
plan {
  method   = method.aes_gcm.bootstrap
  enforced = true
}
`
	if got := bootstrap.LocalEncryption("0123456789abcdef0123456789abcdef"); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

// Scenario: The state ends in the bucket, readable with the stage's key alone (Decision 7:
// the move is cmd/stage's configuration plus the passphrase as the state's fallback).
func TestMoveEncryption(t *testing.T) {
	want := `key_provider "gcp_kms" "stage" {
  kms_encryption_key = "` + testKey + `"
  key_length         = 32
}
method "aes_gcm" "stage" {
  keys = key_provider.gcp_kms.stage
}
key_provider "pbkdf2" "bootstrap" {
  passphrase = "0123456789abcdef0123456789abcdef"
}
method "aes_gcm" "bootstrap" {
  keys = key_provider.pbkdf2.bootstrap
}
state {
  method   = method.aes_gcm.stage
  enforced = true
  fallback {
    method = method.aes_gcm.bootstrap
  }
}
plan {
  method   = method.aes_gcm.stage
  enforced = true
}
`
	got := bootstrap.MoveEncryption("0123456789abcdef0123456789abcdef", testKey)
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if strings.Contains(got, "unencrypted") {
		t.Errorf("an unencrypted method")
	}
}

// Scenario: The state ends in the bucket, readable with the stage's key alone (Decision 7: the
// read-back is cmd/stage's configuration alone).
func TestReadBackEncryptionIsTheStages(t *testing.T) {
	if bootstrap.StageEncryption(testKey) != stage.Encryption(testKey) {
		t.Errorf("the read-back's configuration is not cmd/stage's")
	}
}

// Scenario: An unreadable state stops it (cutover-takes-over-main, design.md Decision 2: main's
// state is read with the rebuild's method primary and main's, on the same key, as fallback).
func TestTakeOverEncryptionReadsMainsAsFallback(t *testing.T) {
	want := `key_provider "gcp_kms" "stage" {
  kms_encryption_key = "` + testKey + `"
  key_length         = 32
}
method "aes_gcm" "stage" {
  keys = key_provider.gcp_kms.stage
}
key_provider "gcp_kms" "main" {
  kms_encryption_key = "` + testKey + `"
  key_length         = 32
}
method "aes_gcm" "main" {
  keys = key_provider.gcp_kms.main
}
state {
  method   = method.aes_gcm.stage
  enforced = true
  fallback {
    method = method.aes_gcm.main
  }
}
plan {
  method   = method.aes_gcm.stage
  enforced = true
}
`
	if got := bootstrap.TakeOverEncryption(testKey); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
