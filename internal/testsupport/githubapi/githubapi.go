// Package githubapi is a fake GitHub REST API for tests: an httptest.Server, started per test,
// that serves the workflow runs a test sets and records every request it gets. It never
// forwards anything.
//
// It serves GET /repos/{owner}/{repo}/actions/runs/{id} from the runs given to SetRun, and
// GET /repos/{owner}/{repo}/collaborators/{login}/permission from the roles given to SetRole,
// and the GitHub App paths of apps.go (installations, installation tokens and their revocation,
// for the Apps given to SetApp), and the repository and label paths of labels.go (GET a
// repository, PATCH its settings, visibility or name, GET one label or the list, POST a new one,
// PATCH or DELETE one, for the
// repositories given to SetRepo, SetRepository and SetLabel; repositories.go creates and
// generates repositories; the labels issues carry, given by LabelIssue,
// follow a rename and a deletion), and the web flow and GET /user of webflow.go (for the
// sign-in given to SetSignIn; the web flow on its own address, WebURL), the issue types of
// issuetypes.go (GET and POST /orgs/{org}/issue-types, and POST /graphql for the mutation
// updateIssueType only), the issue fields of issuefields.go (GET and POST /orgs/{org}/issue-fields,
// PATCH one, and the values issues have in them), the projects of projects.go (GET /orgs/{org}/projectsV2/{number}, and
// its /fields; updateProjectV2 and updateProjectV2Field on /graphql; its linked repositories,
// projectrepositories.go, on /graphql), who may open issues on a repository (issuepolicy.go, on
// /graphql), the environments of environments.go (GET, PUT and DELETE one, its deployment branch policies, and GET /users/{login}), a repository's topics (topics.go: shown in the repository, PUT as a whole), and the branch and pull request paths of branches.go (lists a page at a
// time and a branch's delete, for the branches and pull requests given to SetBranch and
// SetPull). It answers 404 for an unknown run, login, repository or
// label, for a repository given to HideRepo, and for any other path (405 for another method),
// so a stray request shows up in Requests, bodies included. Fail makes it answer every request
// with one status and body, and FailWrites every request but a GET or a GraphQL query.
package githubapi

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Run is one workflow run as GitHub returns it, reduced to the fields Tackler reads.
type Run struct {
	ID         int64
	Path       string // .github/workflows/plan.yaml
	HeadBranch string
	HeadSHA    string
	HeadTree   string // head_commit.tree_id; empty is a null head_commit
	Event      string // push, workflow_dispatch, …
	Status     string // queued, in_progress, completed
	Conclusion string // success, failure, …; empty is JSON null
	// Repository is repository.full_name; empty means the repository the run is set for.
	Repository string
	// JSON, when set, is served as the whole body instead of the fields above.
	JSON string
}

// Request is one request the server got.
type Request struct {
	Method string
	Path   string
	Query  string
	// Authorization is the Authorization header as sent; Token is its bearer token, or ""
	// when it is not "Bearer <token>".
	Authorization string
	Token         string
	// Body is the request's body as sent.
	Body string
}

// Server is a running fake.
type Server struct {
	srv *httptest.Server
	web *httptest.Server // GitHub's web flow, /login/oauth/… only (webflow.go)

	mu       sync.Mutex
	runs     map[string]Run    // "<owner>/<repo>/<id>" -> run
	roles    map[string]string // "<owner>/<repo>/<login>" -> role
	requests []Request
	failCode int
	failBody string
	// users are the people GitHub knows, lower-cased login -> ID; ignoreBypass makes writes of an
	// environment leave can_admins_bypass alone; policiesMade numbers the branch policies made
	// (environments.go).
	users           map[string]int64
	ignoreBypass    bool
	omitBypass      bool
	refusedBranches []string
	policiesMade    int
	// lastRuleset numbers the rulesets the fake creates (rulesets.go).
	lastRuleset int64
	// writeFailCode and writeFailBody answer every request but a GET or a GraphQL query (FailWrites).
	writeFailCode int
	writeFailBody string
	// pathFails answer one method and path: "<method> <path>" -> the answer (FailPath).
	pathFails map[string]failure
	// hangs are the "<method> <path>"s never answered (HangPath); released closes when the
	// test ends, before the servers that call the fake close.
	t        testing.TB
	hangs    map[string]bool
	released chan struct{}

	// GitHub Apps (apps.go).
	apps       map[string]App // client ID -> App
	refusals   []refusal
	tokens     []*Token
	made       int
	revoked    map[string]bool
	revokeFail int

	// Repositories and their labels (labels.go): lower-cased "<owner>/<repo>" -> repository.
	// reposMade counts the repositories made, for their node IDs.
	repos     map[string]*repository
	reposMade int

	// Manifest codes (conversions.go): code -> what it converts into, once.
	conversions map[string]Conversion

	// The web flow's sign-in (webflow.go).
	signIn SignIn

	// Organizations' installed Apps (installations.go): lower-cased org -> its list.
	installations map[string][]Installation
	// The next page the last page names instead of none (SetInstallationsNext).
	installationsNext map[string]string
	// Apps GitHub knows by slug, lower-cased (SetKnownApps).
	knownApps map[string]bool

	// Organizations' issue types (issuetypes.go): lower-cased org -> its types, in the order
	// they were made; typesMade counts the types made, for their IDs; issueTypeOf is the node
	// ID of the type each issue has, by lower-cased "<owner>/<repo>#<number>".
	issueTypes  map[string]*[]*issueType
	typesMade   int
	issueTypeOf map[string]string

	// Organizations' issue fields and the values issues have in them (issuefields.go).
	issueFields issueFieldState

	// Organizations' projects (projects.go): lower-cased org -> number -> project;
	// projectsMade counts the projects given, for their node IDs.
	projects     map[string]map[int]*Project
	projectsMade int
	// What projects hold, by node ID; projectIDs counts the field and option IDs given.
	projectData map[string]*projectData
	projectIDs  int
}

var (
	runPath  = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/actions/runs/([0-9]+)$`)
	rolePath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/collaborators/([^/]+)/permission$`)
)

// permissions are the legacy permission GitHub gives with each role: maintain is reported as
// write and triage as read.
var permissions = map[string]string{
	"admin":    "admin",
	"maintain": "write",
	"write":    "write",
	"triage":   "read",
	"read":     "read",
}

// New starts a fake with no runs; it is closed when the test ends.
func New(t testing.TB) *Server {
	t.Helper()
	s := &Server{t: t, runs: map[string]Run{}, roles: map[string]string{}, released: make(chan struct{})}
	s.srv = httptest.NewServer(http.HandlerFunc(s.serveAPI))
	t.Cleanup(s.srv.Close)
	s.web = httptest.NewServer(http.HandlerFunc(s.serveWeb))
	t.Cleanup(s.web.Close)
	return s
}

// URL is the API's address, to give as GITHUB_API_URL (no trailing slash).
func (s *Server) URL() string { return s.srv.URL }

// WebURL is the address of GitHub's web flow, github.com's stand-in (no trailing slash). It
// serves /login/oauth/… only, and the API's address doesn't serve those, so a request sent to
// the wrong one is answered 404.
func (s *Server) WebURL() string { return s.web.URL }

// serveAPI is the API's address: anything but the web flow.
func (s *Server) serveAPI(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, webFlowPrefix) {
		s.record(r)
		notFound(w)
		return
	}
	s.serve(w, r)
}

// serveWeb is the web flow's address: the web flow only.
func (s *Server) serveWeb(w http.ResponseWriter, r *http.Request) {
	if !strings.HasPrefix(r.URL.Path, webFlowPrefix) {
		s.record(r)
		notFound(w)
		return
	}
	s.serve(w, r)
}

// webFlowPrefix starts every path of GitHub's web flow.
const webFlowPrefix = "/login/oauth/"

// SetRun serves run r as run r.ID of repo ("<owner>/<name>"), replacing any earlier one.
func (s *Server) SetRun(repo string, r Run) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.runs[repo+"/"+strconv.FormatInt(r.ID, 10)] = r
}

// SetRole serves login's role on repo ("<owner>/<name>"), such as admin, maintain, write,
// triage or read, replacing any earlier one. A login without a role is answered with 404, as
// GitHub answers for someone who is not a collaborator.
func (s *Server) SetRole(repo, login, role string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.roles[repo+"/"+login] = role
}

// Fail makes every later request get status and body, whatever it asks for.
func (s *Server) Fail(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.failCode, s.failBody = status, body
}

// FailWrites makes every later request that isn't a GET or a GraphQL query get status and body, whatever it asks
// for, and change nothing; those are answered as before, as GitHub does for a token that may
// read but lacks the permission to write.
func (s *Server) FailWrites(status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.writeFailCode, s.writeFailBody = status, body
}

// failure is an answer the fake gives instead of serving a path.
type failure struct {
	status   int
	body     string
	location string // a redirect's Location (RedirectPath)
}

// FailPath makes every later request of method on path get status and body, whatever else is
// set.
func (s *Server) FailPath(method, path string, status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pathFails == nil {
		s.pathFails = map[string]failure{}
	}
	s.pathFails[method+" "+path] = failure{status: status, body: body}
}

// RedirectPath makes every later request of method on path get status (such as 307) with a
// Location header naming location, as a GitHub that sent the client elsewhere.
func (s *Server) RedirectPath(method, path string, status int, location string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pathFails == nil {
		s.pathFails = map[string]failure{}
	}
	s.pathFails[method+" "+path] = failure{status: status, location: location}
}

// StopFailingPath undoes FailPath for method on path.
func (s *Server) StopFailingPath(method, path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.pathFails, method+" "+path)
}

// HangPath makes every later request of method on path go unanswered until the client gives
// up or the test ends, as a GitHub that hangs. It is recorded as any other.
func (s *Server) HangPath(method, path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hangs == nil {
		s.hangs = map[string]bool{}
		// Registered now, so it runs before the cleanups of what was started before.
		s.t.Cleanup(func() { close(s.released) })
	}
	s.hangs[method+" "+path] = true
}

// Requests are the requests received so far, in order.
func (s *Server) Requests() []Request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Request(nil), s.requests...)
}

// record adds r to the requests received, and returns its body, which it leaves readable.
func (s *Server) record(r *http.Request) []byte {
	auth := r.Header.Get("Authorization")
	token := ""
	if rest, ok := strings.CutPrefix(auth, "Bearer "); ok {
		token = rest
	}
	sent, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewReader(sent))
	s.mu.Lock()
	defer s.mu.Unlock()
	s.requests = append(s.requests, Request{
		Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery,
		Authorization: auth, Token: token, Body: string(sent),
	})
	return sent
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	auth := r.Header.Get("Authorization")
	token := ""
	if rest, ok := strings.CutPrefix(auth, "Bearer "); ok {
		token = rest
	}
	sent := s.record(r)
	s.mu.Lock()
	failCode, failBody, location := s.failCode, s.failBody, ""
	hang := s.hangs[r.Method+" "+r.URL.Path]
	if f, ok := s.pathFails[r.Method+" "+r.URL.Path]; ok && failCode == 0 {
		failCode, failBody, location = f.status, f.body, f.location
	}
	if failCode == 0 && r.Method != http.MethodGet && !isGraphQLQuery(r.URL.Path, sent) {
		failCode, failBody = s.writeFailCode, s.writeFailBody
	}
	s.mu.Unlock()
	if hang {
		select {
		case <-r.Context().Done():
		case <-s.released:
		}
		return
	}

	if failCode != 0 {
		if location != "" {
			w.Header().Set("Location", location)
		}
		w.WriteHeader(failCode)
		_, _ = w.Write([]byte(failBody))
		return
	}
	if s.serveApps(w, r, token) {
		return
	}
	if s.serveWebFlow(w, r, token) {
		return
	}
	if s.serveInstallations(w, r, token) {
		return
	}
	if s.serveAppBySlug(w, r, token) {
		return
	}
	if s.serveConversions(w, r) {
		return
	}
	if s.serveIssues(w, r, sent) {
		return
	}
	if s.serveRepositories(w, r, sent) {
		return
	}
	if s.serveRulesets(w, r, sent) {
		return
	}
	if s.serveEnvironments(w, r, sent) {
		return
	}
	if s.serveLabels(w, r, sent) {
		return
	}
	if s.serveIssueTypes(w, r, sent) {
		return
	}
	if s.serveIssueFields(w, r, sent) {
		return
	}
	if s.serveProjects(w, r, sent) {
		return
	}
	if s.serveGraphQL(w, r, sent) {
		return
	}
	if s.serveBranches(w, r) {
		return
	}
	if m := rolePath.FindStringSubmatch(r.URL.Path); m != nil {
		s.serveRole(w, r, m[1], m[2])
		return
	}
	m := runPath.FindStringSubmatch(r.URL.Path)
	if m == nil {
		notFound(w)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	run, ok := s.runs[m[1]+"/"+m[2]]
	s.mu.Unlock()
	if !ok {
		notFound(w)
		return
	}
	body := run.JSON
	if body == "" {
		body = runJSON(m[1], run)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write([]byte(body))
}

func (s *Server) serveRole(w http.ResponseWriter, r *http.Request, repo, login string) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	s.mu.Lock()
	role, ok := s.roles[repo+"/"+login]
	s.mu.Unlock()
	if !ok {
		notFound(w)
		return
	}
	data, err := json.Marshal(struct {
		Permission string `json:"permission"`
		RoleName   string `json:"role_name"`
	}{permissions[role], role})
	if err != nil {
		panic(err)
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_, _ = w.Write(data)
}

func notFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)
	_, _ = w.Write([]byte(`{"message":"Not Found","documentation_url":"https://docs.github.com/rest","status":"404"}`))
}

func runJSON(repo string, r Run) string {
	full := r.Repository
	if full == "" {
		full = repo
	}
	var conclusion *string
	if r.Conclusion != "" {
		conclusion = &r.Conclusion
	}
	type repository struct {
		FullName string `json:"full_name"`
	}
	type commit struct {
		ID     string `json:"id"`
		TreeID string `json:"tree_id"`
	}
	var head *commit
	if r.HeadTree != "" {
		head = &commit{r.HeadSHA, r.HeadTree}
	}
	data, err := json.Marshal(struct {
		ID         int64      `json:"id"`
		Path       string     `json:"path"`
		HeadBranch string     `json:"head_branch"`
		HeadSHA    string     `json:"head_sha"`
		HeadCommit *commit    `json:"head_commit"`
		Event      string     `json:"event"`
		Status     string     `json:"status"`
		Conclusion *string    `json:"conclusion"`
		Repository repository `json:"repository"`
	}{r.ID, r.Path, r.HeadBranch, r.HeadSHA, head, r.Event, r.Status, conclusion, repository{full}})
	if err != nil {
		panic(err)
	}
	return string(data)
}
