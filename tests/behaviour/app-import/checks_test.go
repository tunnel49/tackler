package appimport_test

import (
	"testing"
)

// Scenario: An App that differs from its manifest otherwise is refused
func TestAnAppThatDiffersFromItsManifestOtherwiseIsRefused(t *testing.T) {
	desc := labelsApp(t)
	desc.Description = "something else"
	res, _ := runImport(t, importRun{conversion: &desc})
	stopsWithoutImport(t, res, "description")
	stopsWithoutImport(t, res, "create it again")

	addr := labelsApp(t)
	addr.ExternalURL = "https://evil.example"
	res, _ = runImport(t, importRun{conversion: &addr})
	stopsWithoutImport(t, res, "url")
}
