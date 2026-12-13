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

// Scenario: GitHub can't tell whether the App is public or has a webhook
func TestGitHubCantTellWhetherTheAppIsPublicOrHasAWebhook(t *testing.T) {
	hook := labelsApp(t)
	hook.HookStatus, hook.HookBody = 500, `{"message":"Server Error"}`
	res, _ := runImport(t, importRun{conversion: &hook})
	stopsWithoutImport(t, res, "500: Server Error")

	public := labelsApp(t)
	public.PublicStatus, public.PublicBody = 403, `{"message":"API rate limit exceeded"}`
	res, _ = runImport(t, importRun{conversion: &public})
	stopsWithoutImport(t, res, "403: API rate limit exceeded")
}
