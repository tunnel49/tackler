package grafanainstance

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Alerts is a fake of the folder, receiver and alert rule APIs of the stack with ID 1978734: GET answers 404
// for a name that isn't there, POST makes (409 when it is), PATCH merges as RFC 7386 does (a list is
// replaced as a whole). A receiver's key is answered as secureFields.
type Alerts struct {
	*httptest.Server
	Token   string
	Refuse  map[string]string                    // "<kind>:<name>" or "<kind>" -> a message to refuse a POST or PATCH with (422)
	Objects map[string]map[string]map[string]any // kind -> name -> body
	Methods []string
	Paths   []string
	Types   []string
	Made    []string // "<kind>:<name>" in the order made

	mu sync.Mutex
}

var kinds = map[string]string{
	"folders": "Folder", "receivers": "Receiver", "alertrules": "AlertRule",
}

// NewAlerts starts a fake that accepts token; it is closed when the test ends.
func NewAlerts(t testing.TB, token string) *Alerts {
	t.Helper()
	a := &Alerts{Token: token, Refuse: map[string]string{}, Objects: map[string]map[string]map[string]any{"Folder": {}, "Receiver": {}, "AlertRule": {}}}
	a.Server = httptest.NewServer(http.HandlerFunc(a.serve))
	t.Cleanup(a.Close)
	return a
}

func mergePatch(into, from map[string]any) {
	for k, v := range from {
		if v == nil {
			delete(into, k)
		} else if m, ok := v.(map[string]any); ok {
			if old, ok := into[k].(map[string]any); ok {
				mergePatch(old, m)
				continue
			}
			into[k] = m
		} else {
			into[k] = v
		}
	}
}

func (a *Alerts) serve(w http.ResponseWriter, r *http.Request) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.Methods = append(a.Methods, r.Method)
	a.Paths = append(a.Paths, r.URL.Path)
	a.Types = append(a.Types, r.Header.Get("Content-Type"))
	reply := func(code int, v any) {
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	if r.Header.Get("Authorization") != "Bearer "+a.Token {
		reply(http.StatusUnauthorized, map[string]any{"message": "example: not signed in"})
		return
	}
	// /apis/<group>/v1beta1/namespaces/stacks-1978734/<plural>[/<name>]
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/apis/"), "/")
	groups := map[string]string{"folders": "folder.grafana.app", "receivers": "notifications.alerting.grafana.app", "alertrules": "rules.alerting.grafana.app"}
	if len(parts) < 5 || len(parts) > 6 || parts[1] != "v1beta1" || parts[2] != "namespaces" || parts[3] != "stacks-1978734" ||
		groups[parts[4]] != parts[0] {
		reply(http.StatusNotFound, map[string]any{"message": "example: no " + r.URL.Path})
		return
	}
	kind := kinds[parts[4]]
	name := ""
	if len(parts) == 6 {
		name = parts[5]
	}
	body, _ := io.ReadAll(r.Body)
	var in map[string]any
	_ = json.Unmarshal(body, &in)
	view := func(o map[string]any) map[string]any {
		if kind != "Receiver" {
			return o
		}
		var c map[string]any
		b, _ := json.Marshal(o)
		_ = json.Unmarshal(b, &c)
		for _, i := range c["spec"].(map[string]any)["integrations"].([]any) {
			s := i.(map[string]any)["settings"].(map[string]any)
			delete(s, "authorization_credentials")
			i.(map[string]any)["secureFields"] = map[string]any{"authorization_credentials": true}
		}
		return c
	}
	refusal := func(n string) (string, bool) {
		if m, ok := a.Refuse[kind+":"+n]; ok {
			return m, true
		}
		m, ok := a.Refuse[kind]
		return m, ok
	}
	cur, exists := a.Objects[kind][name]
	switch {
	case r.Method == "GET" && exists:
		reply(http.StatusOK, view(cur))
	case r.Method == "GET":
		reply(http.StatusNotFound, map[string]any{"message": "example: " + kind + " " + name + " not found"})
	case r.Method == "POST" && name == "":
		md, _ := in["metadata"].(map[string]any)
		n, _ := md["name"].(string)
		if m, ok := refusal(n); ok {
			reply(http.StatusUnprocessableEntity, map[string]any{"message": m})
			return
		}
		if _, ok := a.Objects[kind][n]; ok {
			reply(http.StatusConflict, map[string]any{"message": "example: already exists"})
			return
		}
		a.Objects[kind][n] = in
		a.Made = append(a.Made, kind+":"+n)
		reply(http.StatusCreated, view(in))
	case r.Method == "PATCH" && exists && r.Header.Get("Content-Type") == "application/merge-patch+json":
		if m, ok := refusal(name); ok {
			reply(http.StatusUnprocessableEntity, map[string]any{"message": m})
			return
		}
		mergePatch(cur, in)
		reply(http.StatusOK, view(cur))
	default:
		reply(http.StatusMethodNotAllowed, map[string]any{"message": "example: no " + r.Method + " " + r.URL.Path})
	}
}
