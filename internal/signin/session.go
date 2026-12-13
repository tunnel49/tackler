package signin

// Sessions: the approver's token in memory under a random ID (design.md Decision 3).

import (
	"crypto/sha256"
	"fmt"
	"html/template"
	"net/http"
	"time"
)

// session is a signed-in approver's.
type session struct {
	token, login      string
	created, lastUsed time.Time
}

// session is the session r's cookie names, or nil. Sessions are kept by the SHA-256 of their
// ID, so finding one compares no ID byte by byte.
func (s *Service) session(r *http.Request) *session {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sessions[sha256.Sum256([]byte(c.Value))]
}

// home is the signed-in page: who is signed in and the organization's installed Apps.
func (s *Service) home(w http.ResponseWriter, se *session) {
	list, err := s.installations(se.token)
	failed := ""
	if err != nil {
		failed = err.Error()
		fmt.Fprintln(s.cfg.Log, failed)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	homePage.Execute(w, struct {
		Login, Failed string
		Apps          []installation
	}{se.login, failed, list})
}

var homePage = template.Must(template.New("home").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><title>Tackler</title></head>
<body>
<p>Signed in as {{.Login}}</p>
<form method="post" action="/signout"><button type="submit">Sign out</button></form>
{{if .Failed}}<p>{{.Failed}}</p>
{{end}}<table>
<tr><th>App</th><th>Repositories</th><th>Installed</th></tr>
{{range .Apps}}<tr><td>{{.AppSlug}}</td><td>{{.RepositorySelection}}</td><td>{{.CreatedAt.Format "2006-01-02"}}</td></tr>
{{end}}</table>
</body>
</html>
`))
