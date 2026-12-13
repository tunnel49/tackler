// Package console is the console: Tackler's own web page on Cloud Run, where the approver signs
// in with GitHub through the read-only sign-in App (openspec/specs/console-sign-in). The user
// token stays in the server's memory; the browser gets a session cookie only. No script: every
// page is rendered here, every action is a form.
package console

import (
	"fmt"
	"html/template"
	"io"
	"net/http"
	"strings"
	"time"
)

// Handler is the console for the settings in env (design.md of console-sign-in, Decision 3),
// logging to log and telling the time with now.
func Handler(env []string, log io.Writer, now func() time.Time) (http.Handler, error) {
	s, err := readSettings(env)
	if err != nil {
		return nil, err
	}
	c := &console{s: s, log: log, now: now, http: &http.Client{Timeout: 20 * time.Second}}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", c.home)
	mux.HandleFunc("POST /signin", c.signin)
	mux.HandleFunc("GET /callback", c.callback)
	mux.HandleFunc("POST /signout", c.signout)
	mux.HandleFunc("GET /setup", c.setup)
	mux.HandleFunc("GET /style.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = io.WriteString(w, style)
	})
	c.mux = mux
	return c, nil
}

type console struct {
	s        settings
	signins  flows
	setups   flows
	sessions sessions
	secret   secretCache
	http     *http.Client
	mux      *http.ServeMux
	log      io.Writer
	now      func() time.Time
}

// csp lets the page load its own style sheet and post forms to itself and GitHub, and nothing
// else: no script, no frame, no other origin.
const csp = "default-src 'none'; style-src 'self'; img-src 'self'; form-action 'self' https://github.com; frame-ancestors 'none'; base-uri 'none'"

// maxBody is the largest request body served.
const maxBody = 8 << 10

func (c *console) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h := w.Header()
	h.Set("Content-Security-Policy", csp)
	h.Set("Cross-Origin-Opener-Policy", "same-origin")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Cache-Control", "no-store")
	// No form of the console carries more than a few fields: a larger body is refused before
	// any handler runs.
	if _, err := io.Copy(io.Discard, http.MaxBytesReader(w, r.Body, maxBody)); err != nil {
		c.problem(w, http.StatusRequestEntityTooLarge, "That request is too large.")
		return
	}
	c.mux.ServeHTTP(w, r)
}

func (c *console) home(w http.ResponseWriter, r *http.Request) {
	s := c.current(r)
	if s == nil {
		render(w, http.StatusOK, "home", nil)
		return
	}
	type row struct{ Name, Repositories, Installed string }
	var rows []row
	list, err := c.installations(s.token)
	problem := ""
	if err != nil {
		fmt.Fprintf(c.log, "installed Apps: %v\n", err)
		problem = err.Error()
	}
	for _, i := range list {
		installed := i.CreatedAt
		if t, err := time.Parse(time.RFC3339, i.CreatedAt); err == nil {
			installed = t.UTC().Format("2006-01-02")
		}
		rows = append(rows, row{i.AppSlug, i.RepositorySelection, installed})
	}
	render(w, http.StatusOK, "signed-in", map[string]any{"Login": s.user.Login, "Org": c.s.org, "Apps": rows, "Problem": problem})
}

var pages = template.Must(template.New("").Parse(`
{{define "top"}}<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Tackler console</title><link rel="stylesheet" href="/style.css"></head><body><h1>Tackler</h1>{{end}}
{{define "bottom"}}</body></html>
{{end}}
{{define "signed-in"}}{{template "top"}}
<p>Signed in as {{.Login}}</p>
<form method="post" action="/signout"><button type="submit">Sign out</button></form>
<h2>Apps installed on {{.Org}}</h2>
{{if .Problem}}<p class="err">{{.Problem}}</p>{{else}}
<table><thead><tr><th>App</th><th>Repositories</th><th>Installed</th></tr></thead><tbody>
{{range .Apps}}<tr><td>{{.Name}}</td><td>{{.Repositories}}</td><td>{{.Installed}}</td></tr>
{{else}}<tr><td colspan="3">No App is installed.</td></tr>
{{end}}</tbody></table>{{end}}
{{template "bottom"}}{{end}}
{{define "continue"}}<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8"><meta http-equiv="refresh" content="0;url=/"><title>Tackler console</title></head>
<body><p>Signed in. <a href="/">Continue</a></p></body></html>
{{end}}
{{define "problem"}}{{template "top"}}
<p>{{.}}</p>
<p><a href="/">Back</a></p>
{{template "bottom"}}{{end}}
{{define "setup"}}{{template "top"}}
<h2>Create the sign-in App</h2>
<p>This sends the manifest below to GitHub, which shows the App it would create for the organization. Create it there; GitHub then sends you back here with a one-time code.</p>
<form method="post" action="{{.Action}}"><input type="hidden" name="manifest" value="{{.Manifest}}"><button type="submit">Create {{.Name}}</button></form>
<pre>{{.Pretty}}</pre>
{{template "bottom"}}{{end}}
{{define "created"}}{{template "top"}}
<h2>{{.Name}} is created</h2>
<p>Within the hour:</p>
<ol>
<li>Copy the code: <code>{{.Code}}</code></li>
<li>Open <a href="{{.Import}}">Setup · Import an App key</a>, Run workflow, choose {{.Name}}, paste the code, Run workflow.</li>
<li>The run's summary links the install page and names the client ID to commit.</li>
</ol>
<p>The code works once; the import stores the App's client secret in Secret Manager.</p>
{{template "bottom"}}{{end}}
{{define "home"}}{{template "top"}}
<form method="post" action="/signin"><button type="submit">Sign in with GitHub</button></form>
{{template "bottom"}}{{end}}
`))

func render(w http.ResponseWriter, status int, name string, data any) {
	var b strings.Builder
	if err := pages.ExecuteTemplate(&b, name, data); err != nil {
		http.Error(w, "the page can't be shown: "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, b.String())
}

// style is the console's one style sheet (the CSP allows style from the console only).
const style = `body { font: 17px/1.5 system-ui, sans-serif; max-width: 40rem; margin: 2rem auto; padding: 0 1rem; color: #1f2328; }
button { padding: .7rem 1.2rem; font: inherit; font-weight: 600; border: 1px solid #1f883d; border-radius: 8px; background: #1f883d; color: #fff; }
table { border-collapse: collapse; width: 100%; } th, td { text-align: left; padding: .3rem .5rem; border-bottom: 1px solid #d0d7de; }
code { font-size: 1.1rem; word-break: break-all; background: #f6f8fa; padding: .2rem .4rem; border-radius: 4px; }
pre { font-size: .8rem; overflow-x: auto; background: #f6f8fa; padding: .5rem; }
.err { color: #cf222e; }
`
