package githubapi

import (
	"crypto/sha1"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"regexp"
	"slices"
)

// The paths check-code-owners reads: a repository's files and the rules that hold for a branch.
//
//	GET /repos/{owner}/{repo}/contents/{path}?ref={commit or branch}: the file given to SetFile for
//	the branch whose commit (Branch.SHA) or name ref is, with its sha made from the content alone as
//	git does; 404 for any other.
//	GET /repos/{owner}/{repo}/rules/branches/{branch}?per_page&page: the rules given to
//	SetBranchRules, each with its ruleset_id, a page at a time; an empty list for a branch without.
var (
	contentsPath = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/contents/(.+)$`)
	rulesPath    = regexp.MustCompile(`^/repos/([^/]+/[^/]+)/rules/branches/(.+)$`)
)

// SetFile puts a file with content at path on branch of repo ("<owner>/<name>"), which it makes
// exist, without a request. The branch is found by name when the file is read, so it may be set
// before or after the branch.
func (s *Server) SetFile(repo, branch, path, content string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	if r.files == nil {
		r.files = map[string]map[string]string{}
	}
	if r.files[branch] == nil {
		r.files[branch] = map[string]string{}
	}
	r.files[branch][path] = content
}

// SetBranchRules makes the rules of the rulesets with these IDs hold for branch of repo, replacing
// any earlier, without a request.
func (s *Server) SetBranchRules(repo, branch string, rulesetIDs ...int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	if r.branchRules == nil {
		r.branchRules = map[string][]int64{}
	}
	r.branchRules[branch] = rulesetIDs
}

// FailFiles makes every later request for a file on branch of repo get status and body.
func (s *Server) FailFiles(repo, branch string, status int, body string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.repoLocked(repo)
	if r.fileFails == nil {
		r.fileFails = map[string]failure{}
	}
	r.fileFails[branch] = failure{status: status, body: body}
}

// BlobSHA is the sha GitHub gives a file with content.
func BlobSHA(content string) string {
	sum := sha1.Sum([]byte(fmt.Sprintf("blob %d\x00%s", len(content), content)))
	return hex.EncodeToString(sum[:])
}

// serveCodeOwners answers the file and rules paths and reports whether r was one of them.
func (s *Server) serveCodeOwners(w http.ResponseWriter, r *http.Request) bool {
	if m := contentsPath.FindStringSubmatch(r.URL.Path); m != nil {
		if !onlyGet(w, r) {
			return true
		}
		ref := r.URL.Query().Get("ref")
		s.mu.Lock()
		repo, ok := s.visibleLocked(m[1])
		var content string
		var fail failure
		if ok {
			ok = false
			for _, b := range repo.branches {
				if b.Name != ref && (b.SHA == "" || b.SHA != ref) {
					continue
				}
				if f, failing := repo.fileFails[b.Name]; failing {
					fail = f
				}
				content, ok = repo.files[b.Name][m[2]]
				break
			}
		}
		s.mu.Unlock()
		switch {
		case fail.status != 0:
			w.WriteHeader(fail.status)
			_, _ = w.Write([]byte(fail.body))
		case !ok:
			notFound(w)
		default:
			writeJSON(w, http.StatusOK, map[string]any{
				"type": "file", "path": m[2], "sha": BlobSHA(content), "size": len(content),
				"encoding": "base64", "content": base64.StdEncoding.EncodeToString([]byte(content)),
			})
		}
		return true
	}
	if m := rulesPath.FindStringSubmatch(r.URL.Path); m != nil {
		if !onlyGet(w, r) {
			return true
		}
		s.mu.Lock()
		repo, ok := s.visibleLocked(m[1])
		var ids []int64
		if ok {
			ids = slices.Clone(repo.branchRules[m[2]])
		}
		s.mu.Unlock()
		if !ok {
			notFound(w)
			return true
		}
		var out []any
		for _, id := range page(r.URL.Query(), ids) {
			out = append(out, map[string]any{"type": "pull_request", "ruleset_source_type": "Repository", "ruleset_id": id})
		}
		writeJSON(w, http.StatusOK, nonNil(out))
		return true
	}
	return false
}

// DeleteFile takes the file at path off branch of repo, without a request.
func (s *Server) DeleteFile(repo, branch, path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.repoLocked(repo).files[branch], path)
}
