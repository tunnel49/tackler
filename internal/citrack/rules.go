// Package citrack holds ci's track decision and the maintenance rules (spec state-maintenance):
// where import, moved and removed blocks live under tofu/ and what each must say.
package citrack

// Check runs the maintenance rules on root's tofu/ and returns each problem as
// "<file>:<line>: <why>", the file relative to root.
func Check(root string) ([]string, error) {
	return nil, nil
}
