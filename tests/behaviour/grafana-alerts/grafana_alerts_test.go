// Behaviour tests for the program that sets up a receiver and alerts in our Grafana: the scenarios of the
// requirements in openspec/specs/grafana-cloud/spec.md added by the change grafana-alerts-program. The
// services are fakes.
package behaviour_test

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/tunnel49/tackler/internal/grafanaalerts"
	"github.com/tunnel49/tackler/internal/testsupport/grafanacloud"
	"github.com/tunnel49/tackler/internal/testsupport/grafanainstance"
)

const key = "example-receiver-key"

type result struct {
	code int
	out  string
}

type input struct {
	receiver, url, headers, alerts, key, tackler, payload string
}

func first() input {
	return input{receiver: "example-receiver", url: "https://example.test/hook", headers: `{"X-Example":"one"}`, alerts: `[{"name":"a-one","title":"One","query":"count_over_time({a=\"b\"}[10m])","interval":"1m"},
		  {"name":"a-two","title":"Two","query":"sum(rate({c=\"d\"}[10m]))","interval":"2m"}]`, key: key, tackler: grafanacloud.Token}
}

func run(t *testing.T, cloud *grafanacloud.Server, g *grafanainstance.Alerts, in input) result {
	t.Helper()
	args := []string{"-stack", "tunnel49", "-stack-id", "1978734", "-receiver", in.receiver, "-url", in.url, "-alerts", in.alerts}
	if in.headers != "" {
		args = append(args, "-headers", in.headers)
	}
	if in.payload != "" {
		args = append(args, "-payload", in.payload)
	}
	var out bytes.Buffer
	code := grafanaalerts.Main(args, []string{"RECEIVER_KEY=" + in.key, "TF_VAR_token_grafana=" + in.tackler,
		"GRAFANA_CLOUD_API_URL=" + cloud.URL, "GRAFANA_URL=" + g.URL}, &out, &out)
	for _, hidden := range []string{in.key, grafanacloud.Token, grafanacloud.ServiceToken} {
		if hidden != "" && strings.Contains(out.String(), hidden) {
			t.Errorf("the output holds %q:\n%s", hidden, out.String())
		}
	}
	return result{code, out.String()}
}

func fakes(t *testing.T) (*grafanacloud.Server, *grafanainstance.Alerts) {
	return grafanacloud.New(t), grafanainstance.NewAlerts(t, grafanacloud.ServiceToken)
}

func ok(t *testing.T, res result) {
	t.Helper()
	if res.code != 0 {
		t.Fatalf("exit code = %d, want 0:\n%s", res.code, res.out)
	}
}

func wantFailure(t *testing.T, res result, want ...string) {
	t.Helper()
	if res.code != 1 {
		t.Errorf("exit code = %d, want 1:\n%s", res.code, res.out)
	}
	for _, w := range want {
		if !strings.Contains(res.out, w) {
			t.Errorf("the output doesn't hold %q:\n%s", w, res.out)
		}
	}
}

func noAccountLeft(t *testing.T, cloud *grafanacloud.Server) {
	t.Helper()
	if len(cloud.Accounts) != 1 || len(cloud.LiveAccounts) != 0 {
		t.Errorf("service accounts made: %d, still there: %v; want one made and none there", len(cloud.Accounts), cloud.LiveAccounts)
	}
}

func notCalled(t *testing.T, cloud *grafanacloud.Server, g *grafanainstance.Alerts) {
	t.Helper()
	if cloud.Calls != 0 || len(g.Methods) != 0 {
		t.Errorf("Grafana was called: %d, %v", cloud.Calls, g.Methods)
	}
}

func noPut(t *testing.T, g *grafanainstance.Alerts) {
	t.Helper()
	for _, m := range g.Methods {
		if m == "PUT" {
			t.Error("a PUT was sent")
		}
	}
}

func obj(m map[string]any, path ...string) any {
	var cur any = m
	for _, p := range path {
		cur = cur.(map[string]any)[p]
	}
	return cur
}

func settings(g *grafanainstance.Alerts) (map[string]any, map[string]any) {
	integ := obj(g.Objects["Receiver"]["example-receiver"], "spec", "integrations").([]any)
	if len(integ) != 1 {
		return nil, nil
	}
	i := integ[0].(map[string]any)
	return i, i["settings"].(map[string]any)
}

// Scenario: An empty Grafana gets the folder, the receiver and the alerts
func TestAnEmptyGrafanaGetsTheFolderTheReceiverAndTheAlerts(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	if len(g.Objects["Folder"]) != 1 || obj(g.Objects["Folder"]["tackler-alerts"], "spec", "title") != "Alerts" {
		t.Errorf("folders = %v", g.Objects["Folder"])
	}
	if len(g.Objects["Receiver"]) != 1 || len(g.Objects["AlertRule"]) != 2 {
		t.Fatalf("receivers %v, alerts %v", g.Objects["Receiver"], g.Objects["AlertRule"])
	}
	r := g.Objects["Receiver"]["example-receiver"]
	if obj(r, "metadata", "name") != "example-receiver" || obj(r, "spec", "title") != "example-receiver" {
		t.Errorf("receiver = %v", r)
	}
	i, s := settings(g)
	want := map[string]any{"url": "https://example.test/hook", "httpMethod": "POST", "authorization_scheme": "Bearer",
		"authorization_credentials": key, "headers": map[string]any{"X-Example": "one"}}
	if i["type"] != "webhook" || i["version"] != "v1" || i["disableResolveMessage"] != true || !reflect.DeepEqual(s, want) {
		t.Errorf("integration = %v", i)
	}
	for name, want := range map[string][3]string{"a-one": {"One", "1m", `count_over_time({a="b"}[10m])`}, "a-two": {"Two", "2m", `sum(rate({c="d"}[10m]))`}} {
		a := g.Objects["AlertRule"][name]
		if obj(a, "metadata", "annotations", "grafana.app/folder") != "tackler-alerts" ||
			obj(a, "spec", "title") != want[0] || obj(a, "spec", "trigger", "interval") != want[1] ||
			obj(a, "spec", "expressions", "A", "model", "expr") != want[2] ||
			obj(a, "spec", "notificationSettings", "receiver") != "example-receiver" {
			t.Errorf("alert %s = %v", name, a)
		}
	}
	// the folder and the receiver come before the alerts
	if strings.Join(g.Made, " ") != "Folder:tackler-alerts Receiver:example-receiver AlertRule:a-one AlertRule:a-two" {
		t.Errorf("made in the order %v", g.Made)
	}
	noPut(t, g)
	if acc := cloud.Accounts[0]; acc["role"] != "Admin" || !strings.HasPrefix(acc["name"].(string), "tackler-alerts-") {
		t.Errorf("the service account was asked for with %v", acc)
	}
	if cloud.Tokens[0]["secondsToLive"] != float64(600) {
		t.Errorf("the token was asked for with %v", cloud.Tokens[0])
	}
}

// Scenario: An empty Grafana gets the folder, the receiver and the alerts (without extra headers)
func TestWithoutExtraHeaders(t *testing.T) {
	cloud, g := fakes(t)
	in := first()
	in.headers = ""
	ok(t, run(t, cloud, g, in))
	if _, s := settings(g); !reflect.DeepEqual(s["headers"], map[string]any{}) {
		t.Errorf("headers = %v, want an empty map", s["headers"])
	}
}

const template = `{{ coll.Dict "text" (tmpl.Exec "default.message" .) | data.ToJSON }} "q" {'}`

// Scenario: The receiver is given a template for its body
func TestTheReceiverIsGivenATemplateForItsBody(t *testing.T) {
	cloud, g := fakes(t)
	in := first()
	in.payload = template
	ok(t, run(t, cloud, g, in))
	_, s := settings(g)
	want := map[string]any{"url": "https://example.test/hook", "httpMethod": "POST", "authorization_scheme": "Bearer",
		"authorization_credentials": key, "headers": map[string]any{"X-Example": "one"},
		"payload": map[string]any{"template": template}}
	if !reflect.DeepEqual(s, want) {
		t.Errorf("settings = %v", s)
	}
}

// Scenario: The receiver is given no template
func TestTheReceiverIsGivenNoTemplate(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	if _, s := settings(g); s["payload"] != nil {
		t.Errorf("payload = %v, want none", s["payload"])
	} else if _, there := s["payload"]; there {
		t.Errorf("settings has a payload key: %v", s)
	}
}

// Scenario: A receiver that is there gets a template, and loses it again
func TestAReceiverThatIsThereGetsATemplateAndLosesItAgain(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	in := first()
	in.payload = template
	ok(t, run(t, grafanacloud.New(t), g, in))
	if _, s := settings(g); !reflect.DeepEqual(s["payload"], map[string]any{"template": template}) {
		t.Errorf("after the first run: %v", s)
	}
	ok(t, run(t, grafanacloud.New(t), g, first()))
	if _, s := settings(g); s["payload"] != nil {
		t.Errorf("after the second run: %v", s)
	} else if _, there := s["payload"]; there {
		t.Errorf("settings still has a payload key: %v", s)
	}
}

// Scenario: What makes an alert hold
func TestWhatMakesAnAlertHold(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	spec := g.Objects["AlertRule"]["a-one"]["spec"].(map[string]any)
	b, _ := json.Marshal(spec["expressions"])
	want := `{"A":{"datasourceUID":"grafanacloud-logs","model":{"expr":"count_over_time({a=\"b\"}[10m])","queryType":"instant","refId":"A"},` +
		`"queryType":"instant","relativeTimeRange":{"from":"10m","to":"0s"}},` +
		`"B":{"model":{"conditions":[{"evaluator":{"params":[0],"type":"gt"}}],"expression":"A","refId":"B","type":"threshold"},"source":true}}`
	if string(b) != want {
		t.Errorf("expressions = %s\nwant %s", b, want)
	}
	if spec["noDataState"] != "Ok" {
		t.Errorf("noDataState = %v", spec["noDataState"])
	}
}

// Scenario: What an alert does when its query fails
func TestWhatAnAlertDoesWhenItsQueryFails(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	for name, a := range g.Objects["AlertRule"] {
		spec := a["spec"].(map[string]any)
		want := map[string]any{"type": "SimplifiedRouting", "receiver": "example-receiver", "groupBy": []any{"alertname"},
			"groupWait": "5m", "groupInterval": "5m", "repeatInterval": "5d"}
		if spec["execErrState"] != "Error" || !reflect.DeepEqual(spec["notificationSettings"], want) {
			t.Errorf("alert %s = %v", name, spec)
		}
	}
}

// Scenario: The receiver gets another address, key and headers
func TestTheReceiverGetsAnotherAddressKeyAndHeaders(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	in := first()
	in.url, in.key, in.headers = "https://example.test/other", "example-other-key", `{"X-Other":"two"}`
	ok(t, run(t, grafanacloud.New(t), g, in))
	if len(g.Objects["Folder"]) != 1 || len(g.Objects["Receiver"]) != 1 {
		t.Errorf("folders %v receivers %v", g.Objects["Folder"], g.Objects["Receiver"])
	}
	_, s := settings(g)
	if s["url"] != in.url || s["authorization_credentials"] != in.key || !reflect.DeepEqual(s["headers"], map[string]any{"X-Other": "two"}) {
		t.Errorf("settings = %v", s)
	}
	noPut(t, g)
	patched := false
	for i, m := range g.Methods {
		if m == "PATCH" && strings.HasSuffix(g.Paths[i], "/receivers/example-receiver") {
			patched = g.Types[i] == "application/merge-patch+json"
		}
	}
	if !patched {
		t.Errorf("no merge patch of the receiver: %v %v", g.Methods, g.Types)
	}
}

// Scenario: An alert gets another query
func TestAnAlertGetsAnotherQuery(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	in := first()
	in.alerts = `[{"name":"a-one","title":"Uno","query":"other","interval":"3m"},
		{"name":"a-two","title":"Two","query":"sum(rate({c=\"d\"}[10m]))","interval":"2m"}]`
	ok(t, run(t, grafanacloud.New(t), g, in))
	a := g.Objects["AlertRule"]["a-one"]
	if len(g.Objects["AlertRule"]) != 2 || obj(a, "spec", "title") != "Uno" || obj(a, "spec", "trigger", "interval") != "3m" ||
		obj(a, "spec", "expressions", "A", "model", "expr") != "other" {
		t.Errorf("alerts = %v", g.Objects["AlertRule"])
	}
}

// Scenario: One alert more and one less
func TestOneAlertMoreAndOneLess(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	in := first()
	in.alerts = `[{"name":"a-one","title":"One","query":"q","interval":"1m"},{"name":"a-three","title":"Three","query":"q","interval":"1m"}]`
	ok(t, run(t, grafanacloud.New(t), g, in))
	if len(g.Objects["AlertRule"]) != 3 || g.Objects["AlertRule"]["a-two"] == nil || g.Objects["AlertRule"]["a-three"] == nil {
		t.Errorf("alerts = %v", g.Objects["AlertRule"])
	}
	for _, m := range g.Methods {
		if m == "DELETE" {
			t.Error("something was deleted")
		}
	}
}

// Scenario: Grafana refuses the receiver
func TestGrafanaRefusesTheReceiver(t *testing.T) {
	t.Run("making it", func(t *testing.T) {
		cloud, g := fakes(t)
		g.Refuse["Receiver"] = "example: receiver refused"
		wantFailure(t, run(t, cloud, g, first()), "example: receiver refused", "example-receiver")
		if len(g.Objects["AlertRule"]) != 0 {
			t.Errorf("alerts were made: %v", g.Objects["AlertRule"])
		}
		noAccountLeft(t, cloud)
	})
	t.Run("changing it", func(t *testing.T) {
		cloud, g := fakes(t)
		ok(t, run(t, cloud, g, first()))
		g.Refuse["Receiver"] = "example: receiver refused"
		cloud2 := grafanacloud.New(t)
		wantFailure(t, run(t, cloud2, g, first()), "example: receiver refused", "example-receiver")
		noAccountLeft(t, cloud2)
	})
}

// Scenario: Grafana refuses an alert
func TestGrafanaRefusesAnAlert(t *testing.T) {
	cloud, g := fakes(t)
	g.Refuse["AlertRule:a-two"] = "example: alert refused"
	wantFailure(t, run(t, cloud, g, first()), "example: alert refused", "a-two")
	noAccountLeft(t, cloud)
}

// Scenario: Something for the alerts is missing
func TestSomethingForTheAlertsIsMissing(t *testing.T) {
	cases := map[string]func(*input){
		"the key":      func(i *input) { i.key = "" },
		"the name":     func(i *input) { i.receiver = "" },
		"the address":  func(i *input) { i.url = "" },
		"the alerts":   func(i *input) { i.alerts = "" },
		"no alert":     func(i *input) { i.alerts = "[]" },
		"the headers":  func(i *input) { i.headers = "[1]" },
		"alert name":   func(i *input) { i.alerts = `[{"title":"T","query":"q","interval":"1m"}]` },
		"alert title":  func(i *input) { i.alerts = `[{"name":"a","query":"q","interval":"1m"}]` },
		"alert query":  func(i *input) { i.alerts = `[{"name":"a","title":"T","interval":"1m"}]` },
		"alert period": func(i *input) { i.alerts = `[{"name":"a","title":"T","query":"q"}]` },
	}
	for name, change := range cases {
		t.Run(name, func(t *testing.T) {
			cloud, g := fakes(t)
			in := first()
			change(&in)
			wantFailure(t, run(t, cloud, g, in), "grafana-alerts needs")
			notCalled(t, cloud, g)
		})
	}
}

// Scenario: Two alerts have the same name
func TestTwoAlertsHaveTheSameName(t *testing.T) {
	cloud, g := fakes(t)
	in := first()
	in.alerts = `[{"name":"a-one","title":"One","query":"q","interval":"1m"},{"name":"a-one","title":"Two","query":"q","interval":"1m"}]`
	wantFailure(t, run(t, cloud, g, in), "a-one")
	notCalled(t, cloud, g)
}

// Scenario: The program for alerts is run at Plan
func TestTheProgramForAlertsIsRunAtPlan(t *testing.T) {
	cloud, g := fakes(t)
	in := first()
	in.tackler = "none"
	wantFailure(t, run(t, cloud, g, in), "missing")
	notCalled(t, cloud, g)
}

// Scenario: The output of a run holds no key
func TestTheOutputOfARunHoldsNoKey(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first())) // run checks the output for the key and both tokens
	ok(t, run(t, grafanacloud.New(t), g, first()))
}

// Scenario: Grafana's refusal repeats the key
func TestGrafanasRefusalRepeatsTheKey(t *testing.T) {
	for _, k := range []string{key, `example"quoted&key<>`, `example\back/slash`} {
		t.Run(k, func(t *testing.T) {
			cloud, g := fakes(t)
			g.Refuse["Receiver"] = "example: refused with " + k
			in := first()
			in.key = k
			wantFailure(t, run(t, cloud, g, in), "example: refused with")
		})
	}
}

// Scenario: The service account for alerts is gone after a run
func TestTheServiceAccountForAlertsIsGoneAfterARun(t *testing.T) {
	cloud, g := fakes(t)
	ok(t, run(t, cloud, g, first()))
	noAccountLeft(t, cloud)
}

// Scenario: The service account for alerts is gone after a failure
func TestTheServiceAccountForAlertsIsGoneAfterAFailure(t *testing.T) {
	t.Run("making its token fails", func(t *testing.T) {
		cloud, g := fakes(t)
		cloud.RefuseToken = true
		wantFailure(t, run(t, cloud, g, first()), "example: no permission to make a token")
		noAccountLeft(t, cloud)
	})
	// the refusals of the receiver and of an alert are in the scenarios above
}

// Scenario: Deleting the service account for alerts fails
func TestDeletingTheServiceAccountForAlertsFails(t *testing.T) {
	cloud, g := fakes(t)
	cloud.RefuseAccountDelete = true
	wantFailure(t, run(t, cloud, g, first()), "example: no permission to delete a service account", "service account 41")
}
