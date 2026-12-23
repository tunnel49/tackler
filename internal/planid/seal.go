package planid

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// RecordName is the record's name in the sealed directory.
const RecordName = "plan-meta.json"

// LeftOutName is the name, in stage 2's sealed directory, of the record of the modules its plan
// left out (design.md of missing-app-blocks-only-its-modules, Decision 3).
const LeftOutName = "left-out.json"

// leftOutStage is the only stage whose seal may hold LeftOutName.
const leftOutStage = "2-github"

// Record is what the run sealed: its number, its checkout's git tree, the stage, its state generation, the
// modules its plan changes and the objects Apply untaints before its new plan (change
// sealed-untaint), in the order given, and the objects Apply imports (change
// import-declared-state), sorted by address.
type Record struct {
	RunID           string   `json:"run_id"`
	TreeSHA         string   `json:"tree_sha"`
	Stage           string   `json:"stage"`
	StateGeneration string   `json:"state_generation"`
	Modules         []string `json:"modules"`
	Untaint         []string `json:"untaint"`
	Imports         []Import `json:"imports"`
	Move            *Move    `json:"move,omitempty"`
}

// Move is a move of the stage's state Apply makes before its new plan (change
// stage-state-move): from the old state object, at the record's state generation, to the new.
type Move struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Import is an object Apply imports: its address, its ID, its description's path from the
// repository's top (slash-separated) and the SHA-256 of the description's bytes, in lower-case
// hex.
type Import struct {
	To          string `json:"to"`
	ID          string `json:"id"`
	Description string `json:"description"`
	SHA256      string `json:"sha256"`
}

// Sealed reports whether path, relative to the sealed directory and slash-separated, is a
// sealed path of stage: the record, the stage's saved plan, or stage 2's record of the modules
// left out. No provider is one: Apply fetches its own.
func Sealed(stage, p string) bool {
	if p == RecordName {
		return true
	}
	return p == stage+"/plan.tfplan" || (stage == leftOutStage && p == stage+"/"+LeftOutName)
}

// Seal writes dst afresh with the stage's saved plan, copied from stageDir, the files given in
// extra (paths relative to the stage's sealed directory) and the record, and returns the plan ID
// of what it wrote, made on branch.
func Seal(dst, stageDir, branch string, r Record, extra ...File) (ID, error) {
	if err := os.RemoveAll(dst); err != nil {
		return ID{}, err
	}
	into := filepath.Join(dst, r.Stage)
	if err := copyFile(filepath.Join(stageDir, "plan.tfplan"), filepath.Join(into, "plan.tfplan")); err != nil {
		return ID{}, err
	}
	for _, f := range extra {
		if err := os.WriteFile(filepath.Join(into, filepath.FromSlash(f.Path)), f.Content, 0o644); err != nil {
			return ID{}, err
		}
	}
	if r.Modules == nil {
		r.Modules = []string{}
	}
	if r.Untaint == nil {
		r.Untaint = []string{}
	}
	if r.Imports == nil {
		r.Imports = []Import{}
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return ID{}, err
	}
	if err := os.WriteFile(filepath.Join(dst, RecordName), append(data, '\n'), 0o644); err != nil {
		return ID{}, err
	}
	hash, err := HashDir(dst)
	if err != nil {
		return ID{}, err
	}
	return ID{Branch: branch, Run: r.RunID, Hash: hash}, nil
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}
