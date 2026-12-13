package apptoken_test

// Unit tests of the key lookup and the signing by Cloud KMS (design.md of
// apply-credentials-for-stage-2, Decision 6).

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/apptoken"
	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

const (
	ring   = "projects/example-seed/locations/europe-north1/keyRings/example-ring"
	labKey = ring + "/cryptoKeys/key-app-labels"
)

var labels = apptoken.App{Role: "labels", Name: "t49-tackler-labels", ClientID: "Iv-labels"}

func keysList(role string) []string {
	return []string{"kms", "keys", "list", "--project=example-seed", "--location=europe-north1", "--keyring=example-ring",
		"--filter=labels.tackler-role=app-" + role, "--format=value(name)"}
}

// gcloud lists a key by its full name, but asymmetric-sign takes --key as the key's own ID
// (it builds the request's address from --key, --keyring, --location and --project), so every
// call after the listing names the key by its last segment.
var versionsList = []string{"kms", "keys", "versions", "list", "--key=key-app-labels", "--keyring=example-ring",
	"--location=europe-north1", "--project=example-seed", "--filter=state=ENABLED", "--format=value(name)"}

// kms is the test key ring, used through f's gcloud (its runner, so the real gcloud is never run).
func kms(t *testing.T, f *fakecli.Fake) apptoken.KMS {
	return apptoken.KMS{Keyring: ring, Runner: f.Runner()}
}

func TestAKeyIsFoundByItsLabelAndSignsWithItsHighestEnabledVersion(t *testing.T) {
	f := fakecli.InProcess(t)
	f.Answer(t,
		fakecli.Exact(fakecli.Answer{Stdout: labKey + "\n"}, "gcloud", keysList("labels")...),
		fakecli.Exact(fakecli.Answer{Stdout: labKey + "/cryptoKeyVersions/2\n" + labKey + "/cryptoKeyVersions/10\n" + labKey + "/cryptoKeyVersions/9\n"},
			"gcloud", versionsList...),
		fakecli.Prefix(fakecli.Answer{ArgFiles: map[string]string{"--signature-file=": "sig-bytes"}}, "gcloud", "kms", "asymmetric-sign"),
	)
	key, err := kms(t, f).Key(labels)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := key.Sign([]byte("header.claims"))
	if err != nil || string(sig) != "sig-bytes" {
		t.Fatalf("%q, %v", sig, err)
	}
	calls := f.Calls(t)
	if len(calls) != 3 {
		t.Fatalf("%d calls", len(calls))
	}
	sign := calls[2].Args
	want := []string{"kms", "asymmetric-sign", "--key=key-app-labels", "--version=10", "--keyring=example-ring",
		"--location=europe-north1", "--project=example-seed", "--digest-algorithm=sha256"}
	if len(sign) != len(want)+2 || strings.Join(sign[:len(want)], " ") != strings.Join(want, " ") ||
		!strings.HasPrefix(sign[len(want)], "--input-file=") || !strings.HasPrefix(sign[len(want)+1], "--signature-file=") {
		t.Fatalf("sign call %q", sign)
	}
	in := strings.TrimPrefix(sign[len(want)], "--input-file=")
	if !filepath.IsAbs(in) {
		t.Errorf("input file %s is not absolute", in)
	}
	if _, err := os.Stat(filepath.Dir(in)); !os.IsNotExist(err) {
		t.Errorf("the temporary directory %s is left behind", filepath.Dir(in))
	}
}

func TestKeyLookupFailures(t *testing.T) {
	for name, tc := range map[string]struct {
		answer fakecli.Answer
		want   string
	}{
		"none":    {fakecli.Answer{Stdout: "\n"}, "no key labelled tackler-role=app-labels in " + ring},
		"two":     {fakecli.Answer{Stdout: labKey + "\n" + labKey + "-2\n"}, "2 keys labelled tackler-role=app-labels"},
		"refused": {fakecli.Answer{Stderr: "ERROR: PERMISSION_DENIED example-detail\n", Exit: 1}, "the keys of " + ring + " can't be listed: exit status 1: ERROR: PERMISSION_DENIED example-detail"},
	} {
		t.Run(name, func(t *testing.T) {
			f := fakecli.InProcess(t)
			f.Answer(t, fakecli.Exact(tc.answer, "gcloud", keysList("labels")...))
			_, err := kms(t, f).Key(labels)
			if err == nil || err.Error() != tc.want {
				t.Fatalf("error %v, want %s", err, tc.want)
			}
		})
	}
}

func TestAKeyWithoutAnEnabledVersionIsAnError(t *testing.T) {
	for name, tc := range map[string]struct {
		answer fakecli.Answer
		want   string
	}{
		"none":    {fakecli.Answer{Stdout: ""}, "no enabled version of the key labelled tackler-role=app-labels"},
		"refused": {fakecli.Answer{Stderr: "ERROR: example-detail\n", Exit: 1}, "the versions of the key labelled tackler-role=app-labels can't be listed: exit status 1: ERROR: example-detail"},
		"garbled": {fakecli.Answer{Stdout: "not a version\n"}, "no enabled version of the key labelled tackler-role=app-labels"},
	} {
		t.Run(name, func(t *testing.T) {
			f := fakecli.InProcess(t)
			f.Answer(t,
				fakecli.Exact(fakecli.Answer{Stdout: labKey + "\n"}, "gcloud", keysList("labels")...),
				fakecli.Exact(tc.answer, "gcloud", versionsList...))
			_, err := kms(t, f).Key(labels)
			if want := tc.want; err == nil || err.Error() != want {
				t.Fatalf("error %v, want %s", err, want)
			}
		})
	}
}

func TestARefusedSignatureIsAnErrorWithGcloudsWords(t *testing.T) {
	for name, tc := range map[string]struct {
		answer fakecli.Answer
		want   string
	}{
		"refused":      {fakecli.Answer{Stderr: "ERROR: PERMISSION_DENIED example-detail\n", Exit: 1}, "ERROR: PERMISSION_DENIED example-detail"},
		"no signature": {fakecli.Answer{}, "no signature"},
	} {
		answer := tc.answer
		t.Run(name, func(t *testing.T) {
			f := fakecli.InProcess(t)
			f.Answer(t,
				fakecli.Exact(fakecli.Answer{Stdout: labKey + "\n"}, "gcloud", keysList("labels")...),
				fakecli.Exact(fakecli.Answer{Stdout: labKey + "/cryptoKeyVersions/1\n"}, "gcloud", versionsList...),
				fakecli.Prefix(answer, "gcloud", "kms", "asymmetric-sign"))
			key, err := kms(t, f).Key(labels)
			if err != nil {
				t.Fatal(err)
			}
			_, err = key.Sign([]byte("x.y"))
			if want := "Cloud KMS did not sign for t49-tackler-labels: "; err == nil || !strings.HasPrefix(err.Error(), want) || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error %v, want %s", err, want)
			}
		})
	}
}

// TestTheSigningInputIsPrivateAndRemoved runs a gcloud that reports the modes of the input
// file and its directory as the signature.
func TestTheSigningInputIsPrivateAndRemoved(t *testing.T) {
	bin := t.TempDir()
	script := `#!/bin/sh
case "$2 $3" in
"keys list") echo ` + labKey + `;;
"keys versions") echo ` + labKey + `/cryptoKeyVersions/1;;
"asymmetric-sign "*)
  for a in "$@"; do case "$a" in
    --input-file=*) in="${a#--input-file=}";;
    --signature-file=*) out="${a#--signature-file=}";;
  esac; done
  printf '%s %s %s' "$(stat -c %a "$in")" "$(stat -c %a "$(dirname "$in")")" "$(cat "$in")" > "$out";;
*) exit 99;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "gcloud"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	key, err := apptoken.KMS{Keyring: ring, Env: []string{"PATH=" + bin + ":/usr/bin:/bin"}}.Key(labels)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := key.Sign([]byte("header.claims"))
	if err != nil || string(sig) != "600 700 header.claims" {
		t.Fatalf("%q, %v", sig, err)
	}
}
