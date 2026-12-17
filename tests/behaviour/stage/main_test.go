package behaviour_test

import (
	"os"
	"testing"

	tackler "github.com/tunnel49/tackler/internal/stage"
)

// TestMain runs the tests with no wait between attempts to start a state.
func TestMain(m *testing.M) {
	tackler.StartWait = 0
	os.Exit(m.Run())
}
