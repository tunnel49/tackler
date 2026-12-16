package signin_test

import (
	"io"
	"testing"
	"time"

	"github.com/tunnel49/tackler/internal/signin"
)

// Scenario: The server's limits
func TestTheServersLimits(t *testing.T) {
	svc, err := signin.New(signin.Config{
		Env: []string{"APPROVER_GITHUB_ID=1001", "GITHUB_ORG=tunnel49", "SERVICE_URL=https://tackler.example",
			"SIGNIN_SECRET=projects/seed/secrets/signin",
			`SIGNIN_MANIFEST={"name":"t49-tackler-signin","callback_urls":["https://tackler.example/callback"]}`,
			`APP_MANIFESTS=[]`, "KEYRING=projects/seed/locations/europe-north1/keyRings/ring", "APP_KEYS={}",
			"APP_IMPORT_URL=https://github.com/tunnel49/tackler/actions/workflows/app-import.yaml"},
		Log: io.Discard,
	})
	if err != nil {
		t.Fatal(err)
	}
	srv := svc.Server(":8080")
	if srv.Addr != ":8080" || srv.Handler != svc {
		t.Errorf("the server listens on %q and serves %v, want :8080 and the service", srv.Addr, srv.Handler)
	}
	for what, got := range map[string][2]time.Duration{
		"ReadHeaderTimeout": {srv.ReadHeaderTimeout, 10 * time.Second},
		"ReadTimeout":       {srv.ReadTimeout, 15 * time.Second},
		"WriteTimeout":      {srv.WriteTimeout, 60 * time.Second},
		"IdleTimeout":       {srv.IdleTimeout, 120 * time.Second},
	} {
		if got[0] != got[1] {
			t.Errorf("%s = %v, want %v", what, got[0], got[1])
		}
	}
	if srv.MaxHeaderBytes != 16<<10 {
		t.Errorf("MaxHeaderBytes = %d, want %d", srv.MaxHeaderBytes, 16<<10)
	}
}
