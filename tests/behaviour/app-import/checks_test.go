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

// Scenario: An App with a webhook is refused
func TestAnAppWithAWebhookIsRefused(t *testing.T) {
	hooked := labelsApp(t)
	hooked.HookURL = "https://evil.example/hook"
	res, _ := runImport(t, importRun{conversion: &hooked})
	stopsWithoutImport(t, res, "https://evil.example/hook")
	stopsWithoutImport(t, res, "create it again")
}

// Scenario: A public App is refused
func TestAPublicAppIsRefused(t *testing.T) {
	public := labelsApp(t)
	public.Public = true
	res, _ := runImport(t, importRun{conversion: &public})
	stopsWithoutImport(t, res, "public")
	stopsWithoutImport(t, res, "create it again")
}
