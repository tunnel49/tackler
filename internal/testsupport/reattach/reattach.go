// Package reattach serves an OpenTofu provider in the test process, the way provider tests do
// (terraform-plugin-go's debug serving), and gives tofu the TF_REATTACH_PROVIDERS value that
// makes it use that provider instead of starting one: tofu installs nothing for it and stops
// nothing when it exits.
package reattach

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/hashicorp/go-plugin"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6/tf6server"
)

// Env is the name of the variable tofu reads the reattach configuration from.
const Env = "TF_REATTACH_PROVIDERS"

// startTimeout bounds the wait for the server's address.
const startTimeout = 10 * time.Second

// config is one provider's entry in TF_REATTACH_PROVIDERS, keyed by its source address.
type config struct {
	Protocol        string
	ProtocolVersion int
	Pid             int
	Test            bool
	Addr            struct{ Network, String string }
}

// Serve serves the provider newProvider makes under the source address until the test ends
// and returns the value of TF_REATTACH_PROVIDERS that points tofu at it.
func Serve(t testing.TB, address string, newProvider func() provider.Provider) string {
	t.Helper()
	server, err := providerserver.NewProtocol6WithError(newProvider())()
	if err != nil {
		t.Fatalf("reattach: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	configCh := make(chan *plugin.ReattachConfig, 1)
	closeCh := make(chan struct{})
	served := make(chan error, 1)
	go func() {
		served <- tf6server.Serve(address, func() tfprotov6.ProviderServer { return server },
			tf6server.WithDebug(ctx, configCh, closeCh))
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-closeCh:
		case <-time.After(startTimeout):
			t.Errorf("reattach: the provider server for %s did not stop", address)
		}
	})
	var rc *plugin.ReattachConfig
	select {
	case rc = <-configCh:
	case err := <-served:
		t.Fatalf("reattach: serving %s ended before it started: %v", address, err)
	case <-time.After(startTimeout):
		t.Fatalf("reattach: no address for %s after %s", address, startTimeout)
	}
	c := config{Protocol: string(rc.Protocol), ProtocolVersion: rc.ProtocolVersion, Pid: rc.Pid, Test: rc.Test}
	c.Addr.Network, c.Addr.String = rc.Addr.Network(), rc.Addr.String()
	value, err := json.Marshal(map[string]config{address: c})
	if err != nil {
		t.Fatalf("reattach: %v", err)
	}
	return string(value)
}
