package planid

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// Stages are the stages a sealed plan can be of. Stage 1, 1-resman, folded into stage 0
// (tackler#175).
var Stages = []string{"0-org-setup", "2-project-factory", "2-workloads"}

var (
	digits     = regexp.MustCompile(`^[0-9]+$`)
	moduleName = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	runForm    = regexp.MustCompile(`^[1-9][0-9]{0,19}$`)
	commitForm = regexp.MustCompile(`^([0-9a-f]{40}|[0-9a-f]{64})$`)
	sha256Form = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

var errMalformed = errors.New("the record of the sealed plan is malformed")

// Open checks that dir holds exactly what planID names, of that run and of commit sha, with
// nothing outside the seal, and only then lays the stage's sealed files over tofu/<stage>/ of
// root (the working directory; "" is the current directory) and returns the record. A relative
// dir is inside root; messages name it as given. It refuses at the first failing step, and
// places nothing before the last; its messages never hold the record's generation or modules.
func Open(root, dir, planID, sha string) (Record, error) {
	id, err := ParseID(planID) // 1
	if err != nil {
		return Record{}, err
	}
	noPlan := fmt.Errorf("%s holds no sealed plan", dir) // 2
	dir = In(root, dir)
	if st, err := os.Lstat(dir); err != nil || !st.IsDir() {
		return Record{}, noPlan
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) == 0 {
		return Record{}, noPlan
	}
	stage, err := recordStage(dir) // 3
	if err != nil {
		return Record{}, err
	}
	files, err := walk(dir, stage)
	if err != nil {
		return Record{}, err
	}
	if Hash(files) != id.Hash { // 4
		return Record{}, fmt.Errorf("the files of plan run %s don't match plan ID %s: apply only a plan ID that a Plan run showed", id.Run, id)
	}
	r, err := readRecord(dir) // 5
	if err != nil || r.Stage != stage {
		return Record{}, errMalformed
	}
	if r.RunID != id.Run { // 6
		return Record{}, fmt.Errorf("the sealed plan is of run %s, not %s", r.RunID, id.Run)
	}
	if r.HeadSHA != sha {
		return Record{}, fmt.Errorf("the sealed plan was planned at %s, main is now at %s: run Setup · Plan again", short(r.HeadSHA), short(sha))
	}
	for _, im := range r.Imports { // the descriptions, as sealed (Decision 4 of import-declared-state)
		if err := sameDescription(root, im); err != nil {
			return Record{}, err
		}
	}
	target := filepath.Join(root, "tofu", r.Stage) // 7
	if st, err := os.Stat(target); err != nil || !st.IsDir() {
		return Record{}, fmt.Errorf("unknown stage %s", r.Stage)
	}
	for _, f := range files { // 8
		if f.Path == RecordName {
			continue
		}
		if err := place(filepath.Join(root, "tofu", filepath.FromSlash(f.Path)), f); err != nil {
			return Record{}, fmt.Errorf("can't place %s: %s", f.Path, oneLine(err))
		}
	}
	return r, nil
}

// sameDescription checks that the checkout in root holds im's description with the bytes it
// was sealed with. Its messages name the file, never the object.
func sameDescription(root string, im Import) error {
	data, err := os.ReadFile(In(root, filepath.FromSlash(im.Description)))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("the description %s is not in the checkout: run Setup · Plan again", im.Description)
	}
	if err != nil {
		return fmt.Errorf("can't read the description %s: %s", im.Description, oneLine(err))
	}
	if sum := sha256.Sum256(data); hex.EncodeToString(sum[:]) != im.SHA256 {
		return fmt.Errorf("the description %s changed since the plan: run Setup · Plan again", im.Description)
	}
	return nil
}

// recordStage reads only the record's stage, to tell the stage's directory from others.
func recordStage(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, RecordName))
	if err != nil {
		return "", errMalformed
	}
	var r struct {
		Stage string `json:"stage"`
	}
	if err := json.Unmarshal(data, &r); err != nil || r.Stage == "" {
		return "", errMalformed
	}
	return r.Stage, nil
}

// walk lists the files under dir without following links, refusing anything that is not a
// sealed regular file of stage, and any directory outside the stage's: an empty one by its
// own name, another by what it holds. Empty directories inside the stage's are ignored.
func walk(dir, stage string) ([]File, error) {
	var files []File
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		outside := fmt.Errorf("%s is not part of the sealed plan", rel)
		switch {
		case rel == ".":
			return nil
		case d.IsDir():
			if rel == stage || strings.HasPrefix(rel, stage+"/") {
				return nil
			}
			if entries, err := os.ReadDir(p); err != nil || len(entries) == 0 {
				return outside
			}
			return nil
		case d.Type().IsRegular() && Sealed(stage, rel):
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			files = append(files, File{Path: rel, Content: data})
			return nil
		default:
			return outside
		}
	})
	return files, err
}

// readRecord reads the record strictly: every field, no other, of the right form.
func readRecord(dir string) (Record, error) {
	data, err := os.ReadFile(filepath.Join(dir, RecordName))
	if err != nil {
		return Record{}, err
	}
	var raw struct {
		RunID           *string   `json:"run_id"`
		HeadSHA         *string   `json:"head_sha"`
		Stage           *string   `json:"stage"`
		StateGeneration *string   `json:"state_generation"`
		Modules         *[]string `json:"modules"`
		Untaint         *[]string `json:"untaint"`
		Imports         *[]struct {
			To          *string `json:"to"`
			ID          *string `json:"id"`
			Description *string `json:"description"`
			SHA256      *string `json:"sha256"`
		} `json:"imports"`
		Move *struct {
			From *string `json:"from"`
			To   *string `json:"to"`
		} `json:"move"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err != nil {
		return Record{}, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return Record{}, errMalformed
	}
	if raw.RunID == nil || raw.HeadSHA == nil || raw.Stage == nil || raw.StateGeneration == nil || raw.Modules == nil || raw.Untaint == nil || raw.Imports == nil {
		return Record{}, errMalformed
	}
	r := Record{RunID: *raw.RunID, HeadSHA: *raw.HeadSHA, Stage: *raw.Stage, StateGeneration: *raw.StateGeneration, Modules: *raw.Modules}
	if r.Modules == nil {
		r.Modules = []string{}
	}
	if r.Untaint = *raw.Untaint; r.Untaint == nil {
		r.Untaint = []string{}
	}
	r.Imports = []Import{}
	for _, im := range *raw.Imports {
		if im.To == nil || im.ID == nil || im.Description == nil || im.SHA256 == nil {
			return Record{}, errMalformed
		}
		r.Imports = append(r.Imports, Import{To: *im.To, ID: *im.ID, Description: *im.Description, SHA256: *im.SHA256})
	}
	ok := runForm.MatchString(r.RunID) && commitForm.MatchString(r.HeadSHA) &&
		slices.Contains(Stages, r.Stage) && digits.MatchString(r.StateGeneration)
	for _, m := range r.Modules {
		ok = ok && moduleName.MatchString(m)
	}
	// The objects to untaint are handed on separated by spaces (design.md Decision 3 of
	// sealed-untaint): each a distinct literal address, with no white space.
	for i, a := range r.Untaint {
		ok = ok && LiteralAddress(a) && !strings.ContainsFunc(a, unicode.IsSpace) && !slices.Contains(r.Untaint[:i], a)
	}
	// The objects to import are handed on separated by spaces too (design.md Decision 4 of
	// import-declared-state); each description is in the stage's imports/ directory.
	for i, im := range r.Imports {
		ok = ok && LiteralAddress(im.To) && !strings.ContainsFunc(im.To, unicode.IsSpace) &&
			!slices.ContainsFunc(r.Imports[:i], func(o Import) bool { return o.To == im.To }) &&
			im.ID != "" && sha256Form.MatchString(im.SHA256) && underImports(r.Stage, im.Description)
	}
	// A move's objects are handed on as outputs (design.md Decision 5 of stage-state-move).
	if raw.Move != nil {
		if raw.Move.From == nil || raw.Move.To == nil {
			return Record{}, errMalformed
		}
		r.Move = &Move{From: *raw.Move.From, To: *raw.Move.To}
		for _, o := range []string{r.Move.From, r.Move.To} {
			ok = ok && strings.HasPrefix(o, "gs://") && !strings.ContainsFunc(o, unicode.IsSpace)
		}
	}
	if !ok {
		return Record{}, errMalformed
	}
	return r, nil
}

// underImports reports whether p, slash-separated, is a file in the stage's imports/ directory
// or below it, written without . or .. elements.
func underImports(stage, p string) bool {
	rest, ok := strings.CutPrefix(p, "tofu/"+stage+"/imports/")
	return ok && rest != "" && path.Clean(p) == p
}

// place writes f to path, mode 0755 for a provider binary and 0644 otherwise.
func place(path string, f File) error {
	mode := os.FileMode(0o644)
	if _, rest, _ := strings.Cut(f.Path, "/"); strings.HasPrefix(rest, ".terraform/providers/") {
		mode = 0o755
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, f.Content, mode); err != nil {
		return err
	}
	return os.Chmod(path, mode)
}

// In is path p as a program started in the working directory root sees it: a relative p is
// inside root ("" is the current directory).
func In(root, p string) string {
	if root == "" || filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(root, p)
}
