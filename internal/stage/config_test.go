package stage_test

import (
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/stage"
)

func valid() stage.Config {
	return stage.Config{
		Stage: "2-workloads", Bucket: "b", SeedProject: "seed",
		StateKey: "projects/p/locations/europe-north1/keyRings/r/cryptoKeys/k",
	}
}

// Scenario: A setting is missing
func TestValidateNamesAMissingSetting(t *testing.T) {
	for name, clear := range map[string]func(*stage.Config){
		"STATE_BUCKET": func(c *stage.Config) { c.Bucket = "" },
		"STATE_KEY":    func(c *stage.Config) { c.StateKey = "" },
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

// Scenario: The key setting is not a key
func TestValidateRefusesAStateKeyThatIsNotAKey(t *testing.T) {
	for _, k := range []string{"k", "projects/p/locations/l/keyRings/r", "projects/p/locations/l/keyRings/r/cryptoKeys/",
		"projects/p/keyRings/r/cryptoKeys/k", "projects/p/locations/l/keyRings/r/cryptoKeys/k/cryptoKeyVersions/1"} {
		c := valid()
		c.StateKey = k
		if err := c.Validate(); err == nil || !strings.Contains(err.Error(), "STATE_KEY") {
			t.Errorf("%q: %v", k, err)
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
