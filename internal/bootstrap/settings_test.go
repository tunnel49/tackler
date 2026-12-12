package bootstrap_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/bootstrap"
)

// Scenario: A missing setting stops it before any call (design.md Decision 2: the message).
func TestSettingsMissingNamesEachInMainsForm(t *testing.T) {
	_, err := bootstrap.SettingsFrom([]string{"ORG=1"})
	want := "set first: PROJECT (the seed project ID), BILLING (the billing account ID); docs/bootstrap.md reads them with gcloud"
	if err == nil || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

// Scenario: A missing setting stops it before any call (design.md Decision 2: the values).
func TestSettingsReadAndDefaultRepo(t *testing.T) {
	s, err := bootstrap.SettingsFrom([]string{"PROJECT=p", "ORG=o", "BILLING=b", "PLAN=1", "OTHER=x"})
	if err != nil {
		t.Fatal(err)
	}
	if s != (bootstrap.Settings{Project: "p", Org: "o", Billing: "b", Repo: "tunnel49/tackler", Plan: true}) {
		t.Fatalf("%+v", s)
	}
	s, err = bootstrap.SettingsFrom([]string{"PROJECT=p", "ORG=o", "BILLING=b", "REPO=a/b", "PLAN=0"})
	if err != nil || s.Repo != "a/b" || s.Plan {
		t.Fatalf("%+v %v", s, err)
	}
}

// Scenario: A missing setting stops it before any call (exit 2, nothing on stdout).
func TestMainMissingSettingExitsTwo(t *testing.T) {
	t.Setenv("PATH", t.TempDir()) // never the real gcloud
	var out, errb bytes.Buffer
	code := bootstrap.Main(nil, []string{"PATH=/nonexistent"}, &out, &errb)
	if code != 2 || out.Len() != 0 || !strings.Contains(errb.String(), "set first: PROJECT (") {
		t.Fatalf("code %d, stdout %q, stderr %q", code, out.String(), errb.String())
	}
}
