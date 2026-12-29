package githubapi

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
)

// Label is one label of a repository, as GitHub keeps it.
type Label struct {
	Name        string
	Color       string // six hex digits, no #
	Description string
}

// repository is one repository's labels, in the order they were made, and the labels its
// issues carry, by name; a hidden one answers not found, as GitHub does for a repository the
// token can't see.
type repository struct {
	nodeID   string // GitHub's global ID, given by the fake
	labels   []Label
	issues   map[int][]string // issue number -> names of the labels it carries
	full     map[int]Issue    // issue number -> the issue (issues.go), its labels in issues
	hidden   bool
	settings RepoSettings
	// mergeHidden leaves the merge settings out of the repository's answer, as GitHub does for
	// a token without the contents permissions.
	mergeHidden bool
	// issuePolicyHidden leaves out who may open issues (issuepolicy.go).
	issuePolicyHidden bool
	topics            []string   // topics.go
	repository        Repository // repositories.go
	// rulesets by ID (rulesets.go).
	rulesets map[int64]Ruleset
	// Environments by lower-cased name, and what each was after every write (environments.go).
	envs       map[string]*envState
	envHistory map[string][]*Environment
	// Branches and pull requests (branches.go).
	branches []Branch
	pulls    []Pull
	// Files by branch and path, the rules that hold for a branch, and the files' failures by
	// branch (codeowners.go).
	files       map[string]map[string]string
	branchRules map[string][]int64
	fileFails   map[string]failure
}

// HideMergeSettings makes repo ("<owner>/<name>"), which it makes exist, answer without its
// merge settings (delete_branch_on_merge and what merge commits take), as GitHub does for a token without the contents
// permissions; the settings are kept, and RepoSettings still shows them.
func (s *Server) HideMergeSettings(repo string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repoLocked(repo).mergeHidden = true
}

// RepoSettings are the repository settings the fake keeps.
type RepoSettings struct {
	DeleteBranchOnMerge bool
	// PullRequestCreationPolicy says who may open pull requests: all (also when empty, as a new
	// repository has it) or collaborators_only.
	PullRequestCreationPolicy string
	// What squash and merge commits take; GitHub's defaults when empty.
	SquashMergeCommitTitle, SquashMergeCommitMessage string
	MergeCommitTitle, MergeCommitMessage             string
	// What a new repository has on, turned off, and auto-merge, which it has off.
	NoWiki, NoSquashMerge, NoMergeCommit, NoRebaseMerge bool
	AutoMerge                                           bool
	// IssueCreationPolicy says who may open issues, as PullRequestCreationPolicy does; only
	// GraphQL shows and changes it (issuepolicy.go).
	IssueCreationPolicy string
}

// SetRepoSettings gives repo ("<owner>/<name>"), which it makes exist, settings, without a
// request.
func (s *Server) SetRepoSettings(repo string, settings RepoSettings) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repoLocked(repo).settings = settings
}

// RepoSettings are repo's settings now; the zero value for a repository that doesn't exist.
func (s *Server) RepoSettings(repo string) RepoSettings {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r, ok := s.repos[strings.ToLower(repo)]; ok {
		return r.settings
	}
	return RepoSettings{}
}

var (
	labelsPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/labels$`)
	labelPath  = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/labels/(.+)$`)
	repoPath   = regexp.MustCompile(`^/repos/([^/]+)/([^/]+)$`)
)

// SetRepo makes repo ("<owner>/<name>") exist, with no labels if it is new.
func (s *Server) SetRepo(repo string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repoLocked(repo)
}

// HideRepo makes repo ("<owner>/<name>"), which it makes exist, answer not found on every path,
// as GitHub does for a repository the token can't see; its labels are kept, and Labels still
// shows them.
func (s *Server) HideRepo(repo string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.repoLocked(repo).hidden = true
}

// SetLabel puts l in repo ("<owner>/<name>"), which it makes exist, replacing the label of the
// same name (names compare without case, as GitHub's do).
func (s *Server) SetLabel(repo string, l Label) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	if i := r.find(l.Name); i >= 0 {
		r.labels[i] = l
		return
	}
	r.labels = append(r.labels, l)
}

// LabelIssue gives issue number of repo the label named name (compared without case), as a
// change made outside Tackler: no request is recorded. The label must be one of repo's; the
// issue carries it under the label's name from then on, so a rename (a PATCH with new_name)
// keeps it on the issue and a deletion takes it off.
func (s *Server) LabelIssue(repo string, number int, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.repos[strings.ToLower(repo)]
	i := -1
	if ok {
		i = r.find(name)
	}
	if i < 0 {
		panic("githubapi: LabelIssue: " + repo + " has no label " + name)
	}
	if r.issues == nil {
		r.issues = map[int][]string{}
	}
	for _, n := range r.issues[number] {
		if strings.EqualFold(n, name) {
			return
		}
	}
	r.issues[number] = append(r.issues[number], r.labels[i].Name)
}

// IssueLabels are the names of the labels issue number of repo carries, sorted; nil when it
// carries none.
func (s *Server) IssueLabels(repo string, number int) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.repos[strings.ToLower(repo)]
	if !ok || len(r.issues[number]) == 0 {
		return nil
	}
	out := append([]string{}, r.issues[number]...)
	sort.Strings(out)
	return out
}

// DeleteLabel takes the label named name (compared without case) out of repo and off its
// issues, as a change made outside Tackler: no request is recorded. A missing label or
// repository is left as it is.
func (s *Server) DeleteLabel(repo, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.repos[strings.ToLower(repo)]
	if !ok {
		return
	}
	if i := r.find(name); i >= 0 {
		r.renameOnIssues(r.labels[i].Name, "")
		r.labels = append(r.labels[:i], r.labels[i+1:]...)
	}
}

// renameOnIssues puts to in place of the label named from on every issue; an empty to takes
// it off.
func (r *repository) renameOnIssues(from, to string) {
	for number, names := range r.issues {
		kept := names[:0]
		for _, n := range names {
			switch {
			case !strings.EqualFold(n, from):
				kept = append(kept, n)
			case to != "":
				kept = append(kept, to)
			}
		}
		r.issues[number] = kept
	}
}

// Labels are repo's labels, sorted by name; nil for a repository that doesn't exist.
func (s *Server) Labels(repo string) []Label {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.repos[strings.ToLower(repo)]
	if !ok {
		return nil
	}
	out := append([]Label{}, r.labels...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func (s *Server) repoLocked(repo string) *repository {
	if s.repos == nil {
		s.repos = map[string]*repository{}
	}
	key := strings.ToLower(repo)
	r, ok := s.repos[key]
	if !ok {
		s.reposMade++
		r = &repository{nodeID: fmt.Sprintf("R_kgfake%04d", s.reposMade)}
		s.repos[key] = r
	}
	return r
}

// visibleLocked is repo's repository, unless it doesn't exist or is hidden.
func (s *Server) visibleLocked(repo string) (*repository, bool) {
	r, ok := s.repos[strings.ToLower(repo)]
	if !ok || r.hidden {
		return nil, false
	}
	return r, true
}

func (r *repository) find(name string) int {
	for i, l := range r.labels {
		if strings.EqualFold(l.Name, name) {
			return i
		}
	}
	return -1
}

// serveLabels answers the repository path (GET) and the label paths (GET one label, GET the
// list, POST a new label, PATCH or DELETE a label) and reports whether path was one of them.
func (s *Server) serveLabels(w http.ResponseWriter, r *http.Request, body []byte) bool {
	if m := repoPath.FindStringSubmatch(r.URL.Path); m != nil {
		switch r.Method {
		case http.MethodGet:
			s.getRepo(w, m[1], m[2])
		case http.MethodPatch:
			s.editRepo(w, m[1], m[2], body)
		default:
			w.Header().Set("Allow", "GET, PATCH")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return true
	}
	if m := topicsPath.FindStringSubmatch(r.URL.Path); m != nil {
		if r.Method != http.MethodPut {
			w.Header().Set("Allow", "PUT")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return true
		}
		s.putTopics(w, m[1], body)
		return true
	}
	if m := labelsPath.FindStringSubmatch(r.URL.Path); m != nil {
		switch r.Method {
		case http.MethodGet:
			s.listLabels(w, m[1])
		case http.MethodPost:
			s.createLabel(w, m[1], body)
		default:
			w.Header().Set("Allow", "GET, POST")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return true
	}
	if m := labelPath.FindStringSubmatch(r.URL.Path); m != nil {
		switch r.Method {
		case http.MethodGet:
			s.getLabel(w, m[1], m[2])
		case http.MethodPatch:
			s.editLabel(w, m[1], m[2], body)
		case http.MethodDelete:
			s.deleteLabel(w, m[1], m[2])
		default:
			w.Header().Set("Allow", "GET, PATCH, DELETE")
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
		return true
	}
	return false
}

func (s *Server) getRepo(w http.ResponseWriter, owner, name string) {
	s.mu.Lock()
	repo, ok := s.visibleLocked(owner + "/" + name)
	var answer map[string]any
	if ok {
		answer = repoJSON(owner, name, repo)
	}
	s.mu.Unlock()
	if !ok {
		notFound(w)
		return
	}
	if repo.mergeHidden {
		for _, setting := range []string{"delete_branch_on_merge", "squash_merge_commit_title", "squash_merge_commit_message", "merge_commit_title", "merge_commit_message",
			"allow_squash_merge", "allow_merge_commit", "allow_rebase_merge", "allow_auto_merge"} {
			delete(answer, setting)
		}
	}
	writeJSON(w, http.StatusOK, answer)
}

// errUnknownField is a field of a PATCH the fake doesn't keep.
var errUnknownField = errors.New("unknown field")

// errMessageAlone is a merge commit message sent without its title.
var errMessageAlone = errors.New("a commit message without its title")

// errUnknownPolicy is a pull_request_creation_policy GitHub doesn't have.
var errUnknownPolicy = errors.New("unknown pull request creation policy")

// editRepo changes the settings, visibility and name (a rename) a PATCH names; it refuses any field the fake doesn't keep, so
// a request that would change more than asked shows up.
func (s *Server) editRepo(w http.ResponseWriter, owner, name string, body []byte) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		validationFailed(w, "invalid", "body")
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	repo, ok := s.visibleLocked(owner + "/" + name)
	if !ok {
		notFound(w)
		return
	}
	edited, made, newName := repo.settings, repo.repository, name
	for field, raw := range fields {
		var err error
		switch field {
		case "delete_branch_on_merge":
			err = json.Unmarshal(raw, &edited.DeleteBranchOnMerge)
		case "pull_request_creation_policy":
			err = json.Unmarshal(raw, &edited.PullRequestCreationPolicy)
			if p := edited.PullRequestCreationPolicy; err == nil && p != "all" && p != "collaborators_only" {
				err = errUnknownPolicy
			}
		case "has_wiki":
			err = unmarshalOff(raw, &edited.NoWiki)
		case "allow_squash_merge":
			err = unmarshalOff(raw, &edited.NoSquashMerge)
		case "allow_merge_commit":
			err = unmarshalOff(raw, &edited.NoMergeCommit)
		case "allow_rebase_merge":
			err = unmarshalOff(raw, &edited.NoRebaseMerge)
		case "allow_auto_merge":
			err = json.Unmarshal(raw, &edited.AutoMerge)
		case "squash_merge_commit_title":
			err = json.Unmarshal(raw, &edited.SquashMergeCommitTitle)
		case "merge_commit_title":
			err = json.Unmarshal(raw, &edited.MergeCommitTitle)
		case "squash_merge_commit_message", "merge_commit_message":
			// GitHub refuses a message sent without its title.
			if _, ok := fields[strings.TrimSuffix(field, "message")+"title"]; !ok {
				err = errMessageAlone
			} else if field == "merge_commit_message" {
				err = json.Unmarshal(raw, &edited.MergeCommitMessage)
			} else {
				err = json.Unmarshal(raw, &edited.SquashMergeCommitMessage)
			}
		case "visibility":
			err = json.Unmarshal(raw, &made.Visibility)
		case "name":
			err = json.Unmarshal(raw, &newName)
		default:
			err = errUnknownField
		}
		if err != nil {
			validationFailed(w, "invalid", field)
			return
		}
	}
	if !strings.EqualFold(newName, name) {
		if _, taken := s.repos[strings.ToLower(owner+"/"+newName)]; taken {
			validationFailed(w, "already_exists", "name")
			return
		}
		delete(s.repos, strings.ToLower(owner+"/"+name))
		s.repos[strings.ToLower(owner+"/"+newName)] = repo
	}
	repo.settings, repo.repository = edited, made
	writeJSON(w, http.StatusOK, repoJSON(owner, newName, repo))
}

// unmarshalOff takes whether raw, an on/off setting, is off.
func unmarshalOff(raw json.RawMessage, off *bool) error {
	var on bool
	err := json.Unmarshal(raw, &on)
	*off = !on
	return err
}

func repoJSON(owner, name string, r *repository) map[string]any {
	vis := r.repository.Visibility
	if vis == "" {
		vis = "public"
	}
	policy := r.settings.PullRequestCreationPolicy
	if policy == "" {
		policy = "all"
	}
	return map[string]any{
		"node_id":                      r.nodeID,
		"name":                         name,
		"full_name":                    owner + "/" + name,
		"owner":                        map[string]any{"login": owner},
		"visibility":                   vis,
		"private":                      vis == "private",
		"is_template":                  r.repository.IsTemplate,
		"default_branch":               cmp.Or(r.repository.DefaultBranch, "main"),
		"delete_branch_on_merge":       r.settings.DeleteBranchOnMerge,
		"pull_request_creation_policy": policy,
		"squash_merge_commit_title":    cmp.Or(r.settings.SquashMergeCommitTitle, "COMMIT_OR_PR_TITLE"),
		"squash_merge_commit_message":  cmp.Or(r.settings.SquashMergeCommitMessage, "COMMIT_MESSAGES"),
		"merge_commit_title":           cmp.Or(r.settings.MergeCommitTitle, "MERGE_MESSAGE"),
		"merge_commit_message":         cmp.Or(r.settings.MergeCommitMessage, "PR_TITLE"),
		"has_wiki":                     !r.settings.NoWiki,
		"allow_squash_merge":           !r.settings.NoSquashMerge,
		"allow_merge_commit":           !r.settings.NoMergeCommit,
		"allow_rebase_merge":           !r.settings.NoRebaseMerge,
		"allow_auto_merge":             r.settings.AutoMerge,
		"topics":                       append([]string{}, r.topics...),
	}
}

func (s *Server) listLabels(w http.ResponseWriter, repo string) {
	s.mu.Lock()
	rp, ok := s.visibleLocked(repo)
	var labels []map[string]any
	if ok {
		for _, l := range rp.labels {
			labels = append(labels, labelJSON(repo, l))
		}
	}
	s.mu.Unlock()
	if !ok {
		notFound(w)
		return
	}
	if labels == nil {
		labels = []map[string]any{}
	}
	writeJSON(w, http.StatusOK, labels)
}

func (s *Server) getLabel(w http.ResponseWriter, repo, name string) {
	s.mu.Lock()
	rp, ok := s.visibleLocked(repo)
	i := -1
	if ok {
		i = rp.find(name)
	}
	var l Label
	if i >= 0 {
		l = rp.labels[i]
	}
	s.mu.Unlock()
	if i < 0 {
		notFound(w)
		return
	}
	writeJSON(w, http.StatusOK, labelJSON(repo, l))
}

func (s *Server) createLabel(w http.ResponseWriter, repo string, body []byte) {
	var in struct {
		Name        *string `json:"name"`
		Color       *string `json:"color"`
		Description *string `json:"description"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Problems parsing JSON"})
		return
	}
	if in.Name == nil || *in.Name == "" {
		validationFailed(w, "missing_field", "name")
		return
	}
	l := Label{Name: *in.Name, Color: "ededed"}
	if in.Color != nil {
		l.Color = strings.TrimPrefix(*in.Color, "#")
	}
	if in.Description != nil {
		l.Description = *in.Description
	}
	s.mu.Lock()
	rp, ok := s.visibleLocked(repo)
	exists := ok && rp.find(l.Name) >= 0
	if ok && !exists {
		rp.labels = append(rp.labels, l)
	}
	s.mu.Unlock()
	switch {
	case !ok:
		notFound(w)
	case exists:
		validationFailed(w, "already_exists", "name")
	default:
		writeJSON(w, http.StatusCreated, labelJSON(repo, l))
	}
}

// editLabel changes the fields the body names (new_name, color, description) and leaves the
// others as they are, as GitHub's PATCH does; a new name keeps the label on its issues.
func (s *Server) editLabel(w http.ResponseWriter, repo, name string, body []byte) {
	var in struct {
		NewName     *string `json:"new_name"`
		Color       *string `json:"color"`
		Description *string `json:"description"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Problems parsing JSON"})
		return
	}
	s.mu.Lock()
	rp, ok := s.visibleLocked(repo)
	i := -1
	if ok {
		i = rp.find(name)
	}
	taken := false
	var l Label
	if i >= 0 {
		l = rp.labels[i]
		if in.NewName != nil && *in.NewName != "" {
			if j := rp.find(*in.NewName); j >= 0 && j != i {
				taken = true
			} else {
				l.Name = *in.NewName
			}
		}
		if in.Color != nil {
			l.Color = strings.TrimPrefix(*in.Color, "#")
		}
		if in.Description != nil {
			l.Description = *in.Description
		}
		if !taken {
			rp.renameOnIssues(rp.labels[i].Name, l.Name)
			rp.labels[i] = l
		}
	}
	s.mu.Unlock()
	switch {
	case i < 0:
		notFound(w)
	case taken:
		validationFailed(w, "already_exists", "name")
	default:
		writeJSON(w, http.StatusOK, labelJSON(repo, l))
	}
}

// deleteLabel takes the label out of the repository and off its issues, answering 204 with no
// body, as GitHub does; 404 when the label or the repository isn't there.
func (s *Server) deleteLabel(w http.ResponseWriter, repo, name string) {
	s.mu.Lock()
	rp, ok := s.visibleLocked(repo)
	i := -1
	if ok {
		i = rp.find(name)
	}
	if i >= 0 {
		rp.renameOnIssues(rp.labels[i].Name, "")
		rp.labels = append(rp.labels[:i], rp.labels[i+1:]...)
	}
	s.mu.Unlock()
	if i < 0 {
		notFound(w)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validationFailed(w http.ResponseWriter, code, field string) {
	writeJSON(w, http.StatusUnprocessableEntity, map[string]any{
		"message": "Validation Failed",
		"errors":  []map[string]string{{"resource": "Label", "code": code, "field": field}},
	})
}

func labelJSON(repo string, l Label) map[string]any {
	var description any
	if l.Description != "" {
		description = l.Description
	}
	return map[string]any{
		"name":        l.Name,
		"color":       l.Color,
		"description": description,
		"default":     false,
		"url":         "https://api.github.com/repos/" + repo + "/labels/" + l.Name,
	}
}
