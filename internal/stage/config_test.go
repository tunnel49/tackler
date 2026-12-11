package stage_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func valid() stage.Config {
	return stage.Config{
		Stage: "2-workloads", Bucket: "b", SeedProject: "seed",
		KeyRing: "projects/p/locations/europe-north1/keyRings/r",
	}
}

// Scenario: A setting is missing
func TestValidateNamesAMissingSetting(t *testing.T) {
	for name, clear := range map[string]func(*stage.Config){
		"STATE_BUCKET": func(c *stage.Config) { c.Bucket = "" },
		"KEYRING":      func(c *stage.Config) { c.KeyRing = "" },
		"SEED_PROJECT": func(c *stage.Config) { c.SeedProject = "" },
	} {
		c := valid()
		clear(&c)
		err := c.Validate()
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// Scenario: The key ring is not a key ring path
func TestValidateRefusesABadKeyRing(t *testing.T) {
	for _, ring := range []string{"r", "projects/p/keyRings/r", "projects/p/locations/l/keyRings/r/cryptoKeys/k", "projects//locations/l/keyRings/r"} {
		c := valid()
		c.KeyRing = ring
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "key ring") {
			t.Errorf("%q: %v", ring, err)
		}
	}
}

// Scenario: Unknown stage
func TestValidateRefusesAnUnknownStage(t *testing.T) {
	for _, s := range []string{"3-apps", "bootstrap", "../2-workloads", ""} {
		c := valid()
		c.Stage = s
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "stage") {
			t.Errorf("%q: %v", s, err)
		}
	}
}

func TestValidateAcceptsEveryStage(t *testing.T) {
	for _, s := range []string{"0-bootstrap", "1-resman", "2-workloads"} {
		c := valid()
		c.Stage = s
		if err := c.Validate(); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
}

func TestErrorsCarryATitle(t *testing.T) {
	c := valid()
	c.Bucket = ""
	e, ok := c.Validate().(*stage.Error)
	if !ok || e.Title != "stage" {
		t.Fatalf("%#v", c.Validate())
	}
}
