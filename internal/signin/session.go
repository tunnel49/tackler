package signin

// Sessions: the approver's token in memory under a random ID (design.md Decision 3).

import (
	"context"
	"crypto/sha256"
	"fmt"
	"html/template"
	"net/http"
	"time"
)

// session is a signed-in approver's.
type session struct {
	token, login      string
	clientID          string // the sign-in App the token was got under
	created, lastUsed time.Time
}

// A session lives an hour without a request, and 8 hours at most.
const (
	idleLife = time.Hour
	maxLife  = 8 * time.Hour
)

// over reports whether se is past either limit at now.
func (se *session) over(now time.Time) bool {
	return now.Sub(se.lastUsed) > idleLife || now.Sub(se.created) > maxLife
}

// session is the session r's cookie names, or nil. Sessions are kept by the SHA-256 of their
// ID, so finding one compares no ID byte by byte. A session past its limit is ended here.
func (s *Service) session(r *http.Request) *session {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil
	}
	key := sha256.Sum256([]byte(c.Value))
	s.mu.Lock()
	se := s.sessions[key]
	now := s.cfg.Now()
	ended := se != nil && se.over(now)
	switch {
	case ended:
		delete(s.sessions, key)
	case se != nil:
		se.lastUsed = now
	}
	s.mu.Unlock()
	if ended {
		s.end(context.Background(), se)
		return nil
	}
	return se
}

// signOut ends r's session and revokes its token: POST /signout.
func (s *Service) signOut(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		http.Error(w, "Sign out with POST.", http.StatusMethodNotAllowed)
		return
	}
	site, origin := r.Header.Get("Sec-Fetch-Site"), r.Header.Get("Origin")
	if site != "" && site != "same-origin" || origin != "" && origin != s.address {
		fmt.Fprintf(s.cfg.Log, "sign-out: refused: it came from another site (Sec-Fetch-Site %q, Origin %q)\n", site, origin)
		writeProblem(w, http.StatusForbidden, problem{Message: "Sign out from the service's own page."})
		return
	}
	var failed error
	if c, err := r.Cookie(sessionCookie); err == nil {
		key := sha256.Sum256([]byte(c.Value))
		s.mu.Lock()
		se := s.sessions[key]
		delete(s.sessions, key)
		s.mu.Unlock()
		if se != nil {
			failed = s.tryEnd(context.Background(), se)
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Path: "/", MaxAge: -1,
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
	if failed != nil {
		ref := s.reference()
		fmt.Fprintf(s.cfg.Log, "A token couldn't be revoked (reference %s): %q\n", ref, failed.Error())
		writeProblem(w, http.StatusOK, problem{
			Message:   "Signed out, but your GitHub token couldn't be revoked yet: it will be tried again each minute until GitHub expires it, 8 hours after sign-in.",
			Reference: ref,
		})
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// end revokes an ended session's token at GitHub; when it can't, it logs why and keeps the
// session to try again at the next sweep.
func (s *Service) end(ctx context.Context, se *session) {
	if err := s.tryEnd(ctx, se); err != nil {
		fmt.Fprintf(s.cfg.Log, "A token couldn't be revoked: %q\n", err.Error())
	}
}

// tryEnd revokes an ended session's token at GitHub; when it can't, it keeps the session to try
// again at the next sweep and returns why.
func (s *Service) tryEnd(ctx context.Context, se *session) error {
	a, err := s.readApp(ctx)
	if err == nil && a.ClientID != se.clientID {
		err = fmt.Errorf("the sign-in secret now names the App %s, not %s, which the token was got under", a.ClientID, se.clientID)
	}
	if err == nil {
		err = s.revokeAt(ctx, a, se.token)
	}
	if err != nil {
		s.keepToRevoke(se)
	}
	return err
}

// keepToRevoke keeps se, whose token couldn't be revoked, to try again at the next sweep.
func (s *Service) keepToRevoke(se *session) {
	s.mu.Lock()
	s.unrevoked = append(s.unrevoked, se)
	s.mu.Unlock()
}

// home is the signed-in page: who is signed in and the organization's installed Apps.
func (s *Service) home(w http.ResponseWriter, r *http.Request, se *session) {
	list, err := s.installations(r.Context(), se.token)
	failed := ""
	if err != nil {
		failed = err.Error()
		fmt.Fprintf(s.cfg.Log, "The installed Apps couldn't be listed: %q\n", failed)
	}
	installed := false
	for _, in := range list {
		installed = installed || in.AppSlug == s.appName
	}
	var rows []appStatus
	if err == nil {
		var google string // the service's own Google token, got for the first key asked about
		rows = s.statuses(list,
			func(slug string) (bool, error) { return s.appKnown(r.Context(), se.token, slug) },
			func(label string) (bool, error) {
				if google == "" {
					token, err := s.googleToken(r.Context())
					if err != nil {
						return false, err
					}
					google = token
				}
				return s.keyImported(r.Context(), google, label)
			})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	homePage.Execute(w, struct {
		Login, Failed, App string
		NotInstalled       bool
		Apps               []installation
		Tacklers           []appStatus
	}{se.login, failed, s.appName, err == nil && !installed, list, rows})
}

var homePage = template.Must(template.New("home").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><link rel="stylesheet" href="/style.css"><title>Tackler</title></head>
<body>
<header><h1>Tackler</h1><form method="post" action="/signout"><span class="muted">Signed in as {{.Login}}</span> <button type="submit">Sign out</button></form></header>
{{if .Failed}}<p>{{.Failed}}</p>
{{end}}{{if .NotInstalled}}<p>{{.App}} isn't installed on the organization: <a href="https://github.com/apps/{{.App}}/installations/new">install {{.App}}</a>.</p>
{{end}}<h2>Tackler's Apps</h2>
<div class="scroll"><table>
<tr><th>Tackler's App</th><th>Created</th><th>Key imported</th><th>Installed</th><th>Permissions</th><th>Next step</th><th>Blocks</th></tr>
{{range .Tacklers}}<tr><td>{{.Name}}</td>{{range .Checks}}<td class="{{.Class}}">{{.Text}}</td>{{end}}<td>{{range .Links}}<a href="{{.Href}}">{{.Text}}</a> {{end}}</td><td>{{if .Blocks}}Plan leaves out: {{.Blocks}}{{end}}</td></tr>
{{end}}</table></div>
<p class="muted legend">✓ passed · ✗ failed · ⚠ works, but needs attention · – not checked yet (an earlier check must pass first) · n/a doesn't apply to this App · ? couldn't tell (the message says why)</p>
<h2>Installed on the organization</h2>
<table>
<tr><th>App</th><th>Repositories</th><th>Installed</th></tr>
{{range .Apps}}<tr><td>{{.AppSlug}}</td><td>{{.RepositorySelection}}</td><td>{{.CreatedAt.Format "2006-01-02"}}</td></tr>
{{end}}</table>
</body>
</html>
`))

// Sweep ends every session past its limit and revokes its token, with no request needed, and
// forgets every sign-in whose state has expired. The command calls it each minute.
func (s *Service) Sweep() {
	now := s.cfg.Now()
	s.mu.Lock()
	for key, expires := range s.used {
		if now.After(expires) {
			delete(s.used, key)
		}
	}
	s.mu.Unlock()
	s.retryRevocations(context.Background())
	s.endWhere(context.Background(), func(se *session) bool { return se.over(now) })
}

// retryRevocations tries again to revoke the tokens whose revocation failed.
func (s *Service) retryRevocations(ctx context.Context) {
	s.mu.Lock()
	retry := s.unrevoked
	s.unrevoked = nil
	s.mu.Unlock()
	now := s.cfg.Now()
	for _, se := range retry {
		if now.Sub(se.created) > maxLife {
			fmt.Fprintln(s.cfg.Log, "A token wasn't revoked, and isn't tried again: GitHub has expired it, 8 hours after it was got.")
			continue
		}
		s.end(ctx, se)
	}
}

// Stop ends every session and revokes its token before it returns, within cfg.StopWithin: a
// revocation not done by then is logged as failed. The command calls it when it is told to
// stop, once it takes no more requests.
func (s *Service) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.StopWithin)
	defer cancel()
	s.mu.Lock()
	s.stopping = true
	s.mu.Unlock()
	s.retryRevocations(ctx)
	s.endWhere(ctx, func(*session) bool { return true })
}

// endWhere ends every session for which ends is true and revokes its token.
func (s *Service) endWhere(ctx context.Context, ends func(*session) bool) {
	var ended []*session
	s.mu.Lock()
	for key, se := range s.sessions {
		if ends(se) {
			delete(s.sessions, key)
			ended = append(ended, se)
		}
	}
	s.mu.Unlock()
	for _, se := range ended {
		s.end(ctx, se)
	}
}
