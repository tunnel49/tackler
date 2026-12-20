package behaviour_test

import "testing"

// Scenario: Stage 1 is not planned (change remove-stage-1)
func TestStage1IsNotPlanned(t *testing.T) {
	res := startRun(t, planRun{files: map[string]string{stage1.dir() + "/main.tf": ""}})
	succeeded(t, res)
	notReached(t, res, stage1)
	// Stage 0 is still given stage 1's key name: stage 0 makes that key until tackler#176.
	for _, c := range tofuIn(res, bootstrap) {
		keyInput(t, c, "state_keys", wantStateKeys)
	}
}

// stage1 is stage 1, 1-resman, which folded into stage 0: its key is still on the ring.
var stage1 = roStage{
	n: 1, tag: "1", name: "1-resman", short: "resman",
	account: "tackler-resman-ro@" + seed + ".iam.gserviceaccount.com",
	token:   "ya29.token-1",
	key:     "projects/example-seed/locations/europe-north1/keyRings/example-ring/cryptoKeys/key-1",
}
