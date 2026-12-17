// Mechanics of the harness itself.
package stages_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/providerbuild"
)

// The CLI configuration the harness gives a stage that uses Tackler's provider: locally the
// registry is blocked and hashicorp/* comes from the filesystem mirror the caller's
// TF_CLI_CONFIG_FILE names, so that mirror must be kept beside the harness's own; with no such
// configuration (CI) everything but Tackler's provider goes direct.
func TestHarnessConfigurationKeepsTheCallersMirror(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	caller := filepath.Join(dir, "caller.tfrc")
	if err := os.WriteFile(caller, []byte(`provider_installation {
  filesystem_mirror {
    path    = "/somewhere/tofu-mirror"
    include = ["registry.opentofu.org/hashicorp/*"]
  }
  direct {
    exclude = ["registry.opentofu.org/hashicorp/*"]
  }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := cliConfig("/tmp/tackler-mirror", caller)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"filesystem_mirror {\n    path    = \"/tmp/tackler-mirror\"\n    include = [\"tunnel49.local/*/*\"]\n  }",
		"filesystem_mirror {\n    path    = \"/somewhere/tofu-mirror\"\n    include = [\"registry.opentofu.org/hashicorp/*\"]\n  }",
		"direct {\n    exclude = [\"tunnel49.local/*/*\", \"registry.opentofu.org/hashicorp/*\"]\n  }",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the harness's CLI configuration lacks\n%s\ngot:\n%s", want, got)
		}
	}

	direct, err := cliConfig("/tmp/tackler-mirror", "")
	if err != nil {
		t.Fatal(err)
	}
	if direct != providerbuild.CLIConfig("/tmp/tackler-mirror") {
		t.Errorf("without a caller's configuration, the harness's is not Plan's:\n%s", direct)
	}
}

// A caller's mirror may serve more than one source, so its include list names two: both must
// come from the caller's mirror and neither go direct.
func TestHarnessConfigurationKeepsEveryProviderOfTheCallersMirror(t *testing.T) {
	t.Parallel()
	caller := filepath.Join(t.TempDir(), "caller.tfrc")
	if err := os.WriteFile(caller, []byte(`provider_installation {
  filesystem_mirror {
    path    = "/somewhere/tofu-mirror"
    include = ["registry.opentofu.org/hashicorp/*", "registry.opentofu.org/example/*"]
  }
  direct {
    exclude = ["registry.opentofu.org/hashicorp/*", "registry.opentofu.org/example/*"]
  }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := cliConfig("/tmp/tackler-mirror", caller)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"filesystem_mirror {\n    path    = \"/somewhere/tofu-mirror\"\n    include = [\"registry.opentofu.org/hashicorp/*\", \"registry.opentofu.org/example/*\"]\n  }",
		"direct {\n    exclude = [\"tunnel49.local/*/*\", \"registry.opentofu.org/hashicorp/*\", \"registry.opentofu.org/example/*\"]\n  }",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("the harness's CLI configuration lacks\n%s\ngot:\n%s", want, got)
		}
	}
}
