package main

// Behaviour tests: the command as drift.yaml runs it, with a fake gh.

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/tools/internal/run"
)

func env(ws string) func(string) string {
	m := map[string]string{
		"GITHUB_REPOSITORY": "tunnel49/tackler", "GITHUB_SERVER_URL": "https://github.com",
		"GITHUB_RUN_ID": "99", "GITHUB_WORKSPACE": ws,
	}
	return func(k string) string { return m[k] }
}

func TestDriftOpensIssueAndFails(t *testing.T) {
	ws := t.TempDir()
	_ = os.MkdirAll(filepath.Join(ws, "tofu", "1-resman"), 0o755)
	_ = os.WriteFile(filepath.Join(ws, "tofu", "1-resman", "drift.md"), []byte("## Root 1-resman: drift\n~ x\n"), 0o644)
	f := &run.Fake{Responses: []run.Response{{Prefix: "gh issue create", Result: run.Result{Stdout: "https://github.com/tunnel49/tackler/issues/12"}}}}
	var out strings.Builder
	code := cli(context.Background(), []string{"0-bootstrap=success", "1-resman=failure", "2-workloads=success"}, env(ws), f, &out)
	if code != 1 {
		t.Fatalf("code %d", code)
	}
	if !strings.Contains(out.String(), "opened https://github.com/tunnel49/tackler/issues/12") || !strings.Contains(out.String(), "::error title=1-resman: drift::") {
		t.Errorf("out: %q", out.String())
	}
	body := f.Calls[len(f.Calls)-1].Opts.Stdin
	if !strings.Contains(body, "https://github.com/tunnel49/tackler/actions/runs/99") || !strings.Contains(body, "~ x") {
		t.Errorf("body: %s", body)
	}
}

func TestAllCleanClosesAndPasses(t *testing.T) {
	f := &run.Fake{Responses: []run.Response{{Prefix: "gh issue list", Result: run.Result{Stdout: "12"}}}}
	var out strings.Builder
	if code := cli(context.Background(), []string{"0-bootstrap=success", "2-workloads=skipped"}, env(t.TempDir()), f, &out); code != 0 {
		t.Fatalf("code %d, %s", code, out.String())
	}
	if !strings.Contains(out.String(), "closed #12") {
		t.Errorf("out: %q", out.String())
	}
}

func TestGhFailureIsAnnotated(t *testing.T) {
	f := &run.Fake{Responses: []run.Response{{Prefix: "gh issue list", Result: run.Result{Code: 1, Stderr: "HTTP 401"}}}}
	var out strings.Builder
	if code := cli(context.Background(), []string{"0-bootstrap=success"}, env(t.TempDir()), f, &out); code != 1 || !strings.Contains(out.String(), "::error title=drift issue::") {
		t.Fatalf("code %d, %q", code, out.String())
	}
}

func TestUsage(t *testing.T) {
	var out strings.Builder
	if code := cli(context.Background(), []string{"0-bootstrap"}, env(""), &run.Fake{}, &out); code != 2 {
		t.Fatalf("code %d", code)
	}
}
