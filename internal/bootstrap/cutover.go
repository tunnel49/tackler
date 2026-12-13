package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// cutoverMain is the cut-over (gcp-bootstrap cutover; change cutover-takes-over-main). It needs
// the new-organization run's settings (spec cutover: "The cut-over needs its settings").
func cutoverMain(r run.Runner, dir string, environ []string, stdout, stderr io.Writer) int {
	s, err := CutoverSettingsFrom(environ)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	c := &cutover{held: map[string][]string{}, taken: map[string][]string{}, done: map[string]bool{}, s: s, runner: r, clone: dir, environ: environ, stdout: stdout, stderr: stderr, g: newGcloud(r, dir, environ, s.Project)}
	if err := c.run(); err != nil {
		return stopped(stderr, err)
	}
	return 0
}

// CutoverSettings are the cut-over's settings: the new-organization run's, plus the address
// stage 0's essential contact gets (sensitive: never printed).
type CutoverSettings struct {
	NewOrgSettings
	AlertEmail string
}

// CutoverSettingsFrom reads the cut-over's settings from environ. A missing or malformed
// setting is an error naming each one.
func CutoverSettingsFrom(environ []string) (CutoverSettings, error) {
	alert := getenv(environ, "ALERT_EMAIL")
	var also []string
	if alert == "" {
		also = append(also, "ALERT_EMAIL (the address Google's mail for the organization goes to: main's GCP_ALERT_EMAIL)")
	}
	s, err := newOrgSettingsFrom(environ, also)
	return CutoverSettings{NewOrgSettings: s, AlertEmail: alert}, err
}

// cutover is one run of the cut-over.
type cutover struct {
	s      CutoverSettings
	runner run.Runner
	// clone is the clone the cut-over is started in.
	clone          string
	environ        []string
	stdout, stderr io.Writer
	g              gcloud

	names Names
	work  string
	tofu  string
	token string
	// held are the addresses main's state of each stage holds.
	held map[string][]string
	// number is the seed project's number.
	number string
	// imports are the live objects stage 0 declares that are in no state.
	imports []Import
	// updates are the objects stage 0's first Plan changes in place.
	updates []string
	// replaces are the grants stage 0's first Apply replaces.
	replaces []string
	// destroys are the grants stage 0's first Plan destroys that no table lists.
	destroys []string
	// generations are the generations of main's states, by stage: the versions kept.
	generations map[string]string
	// creates are the objects stage 0 declares that aren't live: its first Apply creates them.
	creates []string
	// handedOn is what becomes of stage 1's handed-on object, when its state doesn't hold it:
	// a line of the preview.
	handedOn string
	// accounts are the emails of the seed project's tackler- service accounts.
	accounts []string
	// rewritten are the plain states the rehearsal rewrote, by stage.
	rewritten map[string]string
	// reads are the answers of gcloud reads made while finding imports, by command line.
	reads map[string]liveRead
	// previewed is what the last preview recorded, for a run without PLAN=1.
	previewed *previewRecord
	// done are the stages an earlier run already took over (design.md Decision 6).
	done map[string]bool
	// taken are the entries a preview read in the state of each stage already taken over.
	taken map[string][]string
}

// CutoverWorkDir is the cut-over's work directory for a seed project under home (design.md
// Decision 1 of cutover-takes-over-main).
func CutoverWorkDir(home, project string) string {
	return filepath.Join(WorkDir(home, project), "cutover")
}

func (c *cutover) run() error {
	if c.s.Home == "" {
		return errors.New("HOME is not set: the cut-over keeps its work directory under it")
	}
	pinText, err := os.ReadFile(filepath.Join(c.clone, PinFile))
	if err != nil {
		return fmt.Errorf("run it from the root of a clone of the repository: %v", err)
	}
	pin, err := ParsePin(string(pinText))
	if err != nil {
		return err
	}
	c.work = CutoverWorkDir(c.s.Home, c.s.Project)
	if err := os.MkdirAll(c.work, 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(filepath.Join(c.work, DoneMarker)); err == nil {
		fmt.Fprintln(c.stdout, "Main's states are already taken over: nothing was changed.")
		return nil
	}
	if c.tofu, err = InstallTofu(pin, c.s.Releases, c.work); err != nil {
		return err
	}
	if err := c.findKeys(); err != nil {
		return err
	}
	if err := c.checkBootstrapAccounts(); err != nil {
		return err
	}
	if err := c.findBucket(); err != nil {
		return err
	}
	if err := c.checkLocks(); err != nil {
		return err
	}
	token, err := c.g.call("auth", "print-access-token")
	if err != nil {
		return fmt.Errorf("getting your access token: %v", err)
	}
	c.token = strings.TrimSpace(token)
	record := filepath.Join(c.work, PreviewRecord)
	if recorded, err := os.ReadFile(record); err == nil {
		var previewed previewRecord
		if json.Unmarshal(recorded, &previewed) == nil {
			c.previewed = &previewed
		}
	}
	// The copies of the states are the run's own: none is left behind (design.md Decision 2).
	if err := fresh(filepath.Join(c.work, "read")); err != nil {
		return err
	}
	defer os.RemoveAll(filepath.Join(c.work, "read"))
	for _, stage := range StateKeyStages {
		if err := c.readState(stage); err != nil {
			return err
		}
	}
	if err := c.placeAll(); err != nil {
		return err
	}
	if c.number, err = c.g.call("projects", "describe", c.s.Project, "--format=value(projectNumber)"); err != nil {
		return fmt.Errorf("reading the seed project's number: %v", err)
	}
	c.number = strings.TrimSpace(c.number)
	if err := c.rehearse(); err != nil {
		return err
	}
	if err := c.findHandedOn(); err != nil {
		return err
	}
	changes := map[string]string{}
	for _, stage := range StateKeyStages {
		if c.done[stage] && c.s.Plan {
			changes[stage] = fmt.Sprintf("\nStage %s:\n  already taken over: gs://%s/%s/default.tfstate reads with the rebuild's encryption alone; it is not written again\n",
				stage, c.names.Bucket, stage)
		} else if c.done[stage] {
			changes[stage] = c.previewed.Changes[stage]
		} else {
			var b strings.Builder
			c.printChanges(&b, stage)
			changes[stage] = b.String()
		}
		fmt.Fprint(c.stdout, changes[stage])
	}
	if c.s.Plan {
		entries := map[string][]string{}
		for _, stage := range StateKeyStages {
			if c.done[stage] {
				entries[stage] = c.taken[stage]
			} else {
				entries[stage] = c.entries(stage)
			}
		}
		data, err := json.Marshal(previewRecord{Generations: c.generations, Changes: changes, Entries: entries})
		if err != nil {
			return err
		}
		if err := os.WriteFile(record, data, 0o600); err != nil {
			return fmt.Errorf("recording the preview: %v", err)
		}
		fmt.Fprintln(c.stdout, "\nPLAN=1: nothing was changed. Run it again without PLAN=1 to take main's states over.")
		return nil
	}
	recorded, err := os.ReadFile(record)
	if err != nil {
		return fmt.Errorf("no preview of %s was made: run it with PLAN=1 first, read what it shows, then run it again without", c.s.Project)
	}
	var previewed previewRecord
	if err := json.Unmarshal(recorded, &previewed); err != nil {
		return fmt.Errorf("reading the preview's record %s: %v; run it with PLAN=1 again", record, err)
	}
	for _, stage := range StateKeyStages {
		if c.done[stage] {
			continue
		}
		if g, p := c.generations[stage], previewed.Generations[stage]; g != p {
			return fmt.Errorf("the state of %s has changed since the preview (generation %q, the preview read %q): run it with PLAN=1 again, read what it shows, then run it again without; nothing was changed",
				stage, g, p)
		}
	}
	if !maps.Equal(changes, previewed.Changes) {
		return errors.New("the changes differ from the preview: run it with PLAN=1 again, read what it shows, then run it again without; nothing was changed")
	}
	fmt.Fprintln(c.stdout)
	written, err := c.writeStates()
	if err == nil {
		if err = os.WriteFile(filepath.Join(c.work, DoneMarker), nil, 0o600); err != nil {
			err = fmt.Errorf("marking the cut-over done: %v", err)
		}
	}
	if err != nil && len(written) > 0 {
		return fmt.Errorf("%v; the states of %s are already written and read back: a run again leaves them as they are", err, strings.Join(written, " and "))
	}
	if err != nil {
		return err
	}
	fmt.Fprintln(c.stdout, "\nMain's states are taken over: each is written in the rebuild's layout, with the rebuild's encryption.")
	return nil
}

// writeStates writes each stage's rewritten state to <stage>/default.tfstate, encrypted with the
// rebuild's encryption alone (design.md Decision 2): OpenTofu writes it to a local file, which
// is copied into the bucket. A stage main has no state of is started empty: an apply of a
// configuration with no resource.
func (c *cutover) writeStates() (written []string, err error) {
	dir := filepath.Join(c.work, "write")
	if err := fresh(dir); err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	for _, stage := range StateKeyStages {
		if err := c.writeState(dir, stage); err != nil {
			return written, err
		}
		if !c.done[stage] {
			written = append(written, stage)
		}
	}
	return written, nil
}

// writeState writes the rewritten state of stage, from a directory of its own under dir, and
// reads it back, printing a line once it is; a stage already taken over is left as it is.
func (c *cutover) writeState(dir, stage string) error {
	if c.done[stage] {
		return nil
	}
	state, rewritten := c.rewritten[stage]
	if !rewritten && c.generations[stage] != "" {
		var err error
		if state, err = c.tofuIn(filepath.Join(c.work, "read", stage), stage, TakeOverEncryption(StateKeyPath(c.s.Project, c.names, stage)), nil,
			"state", "pull"); err != nil {
			return err
		}
	}
	sdir := filepath.Join(dir, stage)
	if err := os.MkdirAll(sdir, 0o700); err != nil {
		return err
	}
	// A configuration with no resource and the local backend: OpenTofu applies nothing
	// without one.
	if err := os.WriteFile(filepath.Join(sdir, "main.tf"), []byte("terraform {}\n"), 0o600); err != nil {
		return err
	}
	enc := StageEncryption(StateKeyPath(c.s.Project, c.names, stage))
	steps := [][]string{{"init", "-input=false", "-no-color"}, {"apply", "-input=false", "-no-color", "-auto-approve"}}
	if state != "" {
		steps[1] = []string{"state", "push", "-"}
	}
	if !rewritten {
		steps = append(steps, c.placingSteps(stage)...)
	}
	for _, args := range steps {
		cmd := run.Command{Name: c.tofu, Args: args, Dir: sdir, Env: TofuEnvironment(c.environ, c.token, c.s.Project, enc, nil), Stderr: c.stderr}
		if args[0] == "state" {
			cmd.Stdin = strings.NewReader(state)
		}
		res, err := c.runner.Run(cmd)
		if err != nil {
			return fmt.Errorf("writing the state of %s: %v", stage, err)
		}
		if res.Code != 0 {
			return fmt.Errorf("writing the state of %s: tofu %s exited %d", stage, args[0], res.Code)
		}
	}
	object := "gs://" + c.names.Bucket + "/" + stage + "/default.tfstate"
	generation, _, err := objectGeneration(c.g, object)
	if err != nil {
		return err
	}
	if generation != c.generations[stage] {
		return fmt.Errorf("the state of %s has changed since the preview (generation %q, the preview read %q): run it with PLAN=1 again, read what it shows, then run it again without; it was not written",
			stage, generation, c.generations[stage])
	}
	// The copy succeeds only at the generation read (0: no object), so a write since is never
	// written over (design.md Decision 4).
	match := generation
	if match == "" {
		match = "0"
	}
	if _, err := c.g.call("storage", "cp", "--if-generation-match="+match, filepath.Join(sdir, "terraform.tfstate"), object); err != nil {
		if s := strings.ToLower(err.Error()); strings.Contains(s, "412") || strings.Contains(s, "precondition") || strings.Contains(s, "pre-condition") {
			return fmt.Errorf("the state of %s has changed since the preview (written by someone else before the copy): run it with PLAN=1 again, read what it shows, then run it again without; it was not written", stage)
		}
		return fmt.Errorf("writing %s: %v", object, err)
	}
	if err := c.readBack(stage); err != nil {
		return err
	}
	fmt.Fprintf(c.stdout, "Written and read back: %s", object)
	if g := c.generations[stage]; g != "" {
		fmt.Fprintf(c.stdout, "; main's state is kept as its previous version, generation %s\n", g)
	} else {
		fmt.Fprintln(c.stdout, "; started empty")
	}
	return nil
}

// readBack reads the state of stage written to the bucket with the stage's encryption alone,
// through the gcs backend in a directory of its own, and checks it holds the entries the preview
// showed.
func (c *cutover) readBack(stage string) error {
	return c.readAlone(stage, c.entries(stage), c.stderr)
}

// readAlone reads the state of stage in the bucket with the stage's encryption alone, through
// the gcs backend in a directory of its own, passing OpenTofu's errors on to stderr, and checks
// it holds the entries want.
func (c *cutover) readAlone(stage string, want []string, stderr io.Writer) error {
	held, err := c.listAlone(stage, stderr)
	if err != nil {
		return err
	}
	if problems := entryProblems(held, want); len(problems) > 0 {
		return fmt.Errorf("the state of %s, written and read back, doesn't hold the entries the preview showed: %s", stage, strings.Join(problems, ", "))
	}
	return nil
}

// entryProblems names each entry of want that held lacks, and each entry held that want lacks.
func entryProblems(held, want []string) []string {
	var problems []string
	for _, a := range want {
		if !slices.Contains(held, a) {
			problems = append(problems, "missing "+a)
		}
	}
	for _, a := range held {
		if !slices.Contains(want, a) {
			problems = append(problems, "holding "+a)
		}
	}
	return problems
}

// listAlone reads the state of stage in the bucket with the stage's encryption alone, through
// the gcs backend in a directory of its own, passing OpenTofu's errors on to stderr, and returns
// the entries it holds.
func (c *cutover) listAlone(stage string, stderr io.Writer) ([]string, error) {
	dir := filepath.Join(c.work, "readback", stage)
	defer os.RemoveAll(dir)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("terraform {\n  backend \"gcs\" {}\n}\n"), 0o600); err != nil {
		return nil, err
	}
	env := TofuEnvironment(c.environ, c.token, c.s.Project, StageEncryption(StateKeyPath(c.s.Project, c.names, stage)), nil)
	list := ""
	for _, args := range [][]string{
		{"init", "-input=false", "-no-color", "-backend-config=bucket=" + c.names.Bucket, "-backend-config=prefix=" + stage},
		{"state", "list"},
	} {
		res, err := c.runner.Run(run.Command{Name: c.tofu, Args: args, Dir: dir, Env: env, Stderr: stderr})
		if err != nil {
			return nil, fmt.Errorf("the state of %s, written, can't be read back with its encryption alone: %v", stage, err)
		}
		if res.Code != 0 {
			return nil, fmt.Errorf("the state of %s, written, can't be read back with its encryption alone (tofu %s exited %d)", stage, args[0], res.Code)
		}
		list = res.Stdout
	}
	return listed(list), nil
}

// entries are the entries the preview showed for the state of stage once taken over: main's,
// moved or removed, and stage 0's imports.
func (c *cutover) entries(stage string) []string {
	var out []string
	for _, a := range c.held[stage] {
		switch p, _ := Place(stage, a); p.Placing {
		case Moved:
			out = append(out, p.To)
		case Removed:
		default:
			out = append(out, a)
		}
	}
	if stage == "0-bootstrap" {
		for _, i := range c.imports {
			out = append(out, i.Address)
		}
	}
	return out
}

// placingSteps are the OpenTofu state commands that place main's entries of stage in a copy of
// its state: a move to the rebuild's address, or a removal; an entry kept or left to be
// deleted stays as it is.
func (c *cutover) placingSteps(stage string) [][]string {
	var steps [][]string
	for _, a := range c.held[stage] {
		switch p, _ := Place(stage, a); p.Placing {
		case Moved:
			steps = append(steps, []string{"state", "mv", a, p.To})
		case Removed:
			steps = append(steps, []string{"state", "rm", a})
		}
	}
	return steps
}

// DoneMarker is the file, in the cut-over's work directory, that marks it done: later runs end
// at once (design.md Decision 6).
const DoneMarker = "done"

// PreviewRecord is the file, in the cut-over's work directory, where a preview records what it
// read (design.md Decision 4).
const PreviewRecord = "preview.json"

// previewRecord is what a preview records.
type previewRecord struct {
	// Generations are the generations of main's states the preview read, by stage.
	Generations map[string]string `json:"generations"`
	// Changes are the change lines it printed, by stage.
	Changes map[string]string `json:"changes"`
	// Entries are the entries it showed each stage's state holding once taken over.
	Entries map[string][]string `json:"entries"`
}

// placeAll stops the cut-over when an entry of main's states is at an address no table knows
// (design.md Decision 3), naming each, per stage.
func (c *cutover) placeAll() error {
	var problems []string
	for _, stage := range StateKeyStages {
		var unknown []string
		for _, a := range c.held[stage] {
			if _, ok := Place(stage, a); !ok {
				unknown = append(unknown, a)
			}
		}
		if len(unknown) > 0 {
			problems = append(problems, fmt.Sprintf("the state of %s holds %s", stage, strings.Join(unknown, ", ")))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s: an address that is neither the rebuild's nor one the cut-over can place; nothing was changed (docs/cutover.md)",
			strings.Join(problems, "; "))
	}
	return nil
}

// printChanges prints to w, under a heading, what the cut-over changes in the state of stage.
func (c *cutover) printChanges(w io.Writer, stage string) {
	fmt.Fprintf(w, "\nStage %s:\n", stage)
	c.printPlaced(w, stage, Moved, func(a string, p Placement) string { return "  move    " + a + " → " + p.To })
	if stage == "0-bootstrap" {
		for _, i := range c.imports {
			fmt.Fprintf(w, "  import  %s = %s\n", i.Address, i.ID)
		}
		for _, a := range c.creates {
			fmt.Fprintf(w, "  create  %s (not live: %s's first Apply creates it)\n", a, stage)
		}
	}
	if stage == "0-bootstrap" {
		for _, a := range c.updates {
			fmt.Fprintf(w, "  update  %s (changed in-place by %s's first Apply)\n", a, stage)
		}
		for _, a := range c.replaces {
			fmt.Fprintf(w, "  ⚠ replace %s (a grant whose condition changes: %s's first Apply destroys it and creates it again)\n", a, stage)
		}
	}
	if stage == "1-resman" && c.handedOn != "" {
		fmt.Fprintln(w, c.handedOn)
	}
	c.printPlaced(w, stage, Removed, func(a string, _ Placement) string {
		return "  remove  " + a + " (a data source: dropped from the state, read again by " + stage + "'s code)"
	})
	c.printPlaced(w, stage, Deleted, func(a string, _ Placement) string {
		return "  ⚠ destroy " + a + " (not managed by the rebuild: it stays in the state, and " + stage + "'s first Apply deletes it)"
	})
	c.printPlaced(w, stage, Dropped, func(a string, _ Placement) string {
		return "  ⚠ destroy " + a + " (a grant the rebuild drops: it stays in the state, and " + stage + "'s first Apply removes it)"
	})
	if stage == "0-bootstrap" {
		for _, a := range c.destroys {
			fmt.Fprintf(w, "  ⚠ destroy %s (a grant %s's first Plan destroys: %s's first Apply removes it)\n", a, stage, stage)
		}
	}
	fmt.Fprintf(w, "  state   written to gs://%s/%s/default.tfstate, encrypted with the key labelled tackler-role=state-%s (%s)",
		c.names.Bucket, stage, stage, c.names.StateKeys[stage])
	if g := c.generations[stage]; g != "" {
		fmt.Fprintf(w, "; main's state is kept as its previous version, generation %s\n", g)
	} else {
		fmt.Fprintln(w, "; main has none: it is started empty")
	}
}

// HandedOnAddress is stage 1's handed-on object, outputs/1-resman.json.
const HandedOnAddress = "google_storage_bucket_object.outputs"

// findHandedOn finds whether stage 1's first Apply creates its handed-on object, when main's
// state doesn't hold it. Main's placeholder is never imported (design.md Decision 3): the
// first Apply writes over it.
func (c *cutover) findHandedOn() error {
	if slices.Contains(c.held["1-resman"], HandedOnAddress) {
		return nil
	}
	object := "gs://" + c.names.Bucket + "/outputs/1-resman.json"
	there, err := objectExists(c.g, object)
	if err != nil {
		return err
	}
	c.handedOn = "  create  " + HandedOnAddress + " (1-resman's first Apply creates it"
	if there {
		c.handedOn += ", and writes over the existing " + object + ", main's placeholder: it is not imported"
	}
	c.handedOn += ")"
	return nil
}

// printPlaced prints to w a line for each entry of main's state of stage placed so.
func (c *cutover) printPlaced(w io.Writer, stage string, placing Placing, line func(string, Placement) string) {
	for _, a := range c.held[stage] {
		if p, _ := Place(stage, a); p.Placing == placing {
			fmt.Fprintln(w, line(a, p))
		}
	}
}

// KeyLabels are the tackler-role labels of the seven keys stage 0 finds by label, in order.
func KeyLabels() []string {
	var out []string
	for _, s := range StateKeyStages {
		out = append(out, "state-"+s)
	}
	for _, a := range AppKeyRoles {
		out = append(out, "app-"+a)
	}
	return out
}

// findKeys finds the key ring and the seven keys by label, as stage 0's Plan does; each label
// missing stops it, naming them all.
func (c *cutover) findKeys() error {
	out, err := c.g.call("kms", "keyrings", "list", "--location="+Location, "--format=value(name.basename())")
	if err != nil {
		return fmt.Errorf("reading the key rings: %v", err)
	}
	ring, err := exactlyOne("key ring", strings.Fields(out), fmt.Sprintf("no key ring in %s (%s)", c.s.Project, Location))
	if err != nil {
		return err
	}
	out, err = c.g.call("kms", "keys", "list", "--keyring="+ring, "--location="+Location, "--format=json")
	if err != nil {
		return fmt.Errorf("reading the keys of %s: %v", ring, err)
	}
	var listed []struct {
		Name   string            `json:"name"`
		Labels map[string]string `json:"labels"`
	}
	if err := json.Unmarshal([]byte(out), &listed); err != nil {
		return fmt.Errorf("reading the keys of %s: %v", ring, err)
	}
	labelled := map[string][]string{}
	for _, k := range listed {
		role := k.Labels["tackler-role"]
		labelled[role] = append(labelled[role], path.Base(k.Name))
	}
	var missing, twice []string
	for _, l := range KeyLabels() {
		switch n := len(labelled[l]); {
		case n == 0:
			missing = append(missing, "tackler-role="+l)
		case n > 1:
			twice = append(twice, fmt.Sprintf("tackler-role=%s (%s)", l, strings.Join(labelled[l], ", ")))
		}
	}
	var problems []string
	if len(missing) > 0 {
		problems = append(problems, fmt.Sprintf("no key labelled %s in key ring %s", strings.Join(missing, ", "), ring))
	}
	if len(twice) > 0 {
		problems = append(problems, "more than one key labelled "+strings.Join(twice, "; "))
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s: stage 0 finds each of its keys by label, and the cut-over creates none (docs/cutover.md)",
			strings.Join(problems, "; "))
	}
	c.names = Names{KeyRing: ring, StateKeys: map[string]string{}, AppKeys: map[string]string{}}
	for _, s := range StateKeyStages {
		c.names.StateKeys[s] = labelled["state-"+s][0]
	}
	for _, a := range AppKeyRoles {
		c.names.AppKeys[a] = labelled["app-"+a][0]
	}
	return nil
}

// checkBootstrapAccounts lists the seed project's tackler- accounts and stops the cut-over when tackler-bootstrap-ro or -rw is missing: stage
// 0's Plan and Apply run as them, so its first Apply can't create them.
func (c *cutover) checkBootstrapAccounts() error {
	out, err := c.g.call("iam", "service-accounts", "list", "--project="+c.s.Project, "--filter=email~^tackler-", "--format=value(email)")
	if err != nil {
		return fmt.Errorf("reading the seed project's service accounts: %v", err)
	}
	found := strings.Fields(out)
	c.accounts = found
	var missing []string
	for _, k := range []string{"ro", "rw"} {
		a := "tackler-bootstrap-" + k + "@" + c.s.Project + ".iam.gserviceaccount.com"
		if !slices.Contains(found, a) {
			missing = append(missing, a)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("no service account %s: stage 0's Plan and Apply run as it, so its first Apply can't create it, and the cut-over creates none (docs/cutover.md)",
			strings.Join(missing, ", "))
	}
	return nil
}

// findBucket finds the state bucket by its label and stops the cut-over when it keeps no
// previous versions: each rewritten state keeps main's as a previous version (design.md).
func (c *cutover) findBucket() error {
	out, err := c.g.call("storage", "buckets", "list", "--project="+c.s.Project, "--filter=labels.tackler-role=state", "--format=value(name)")
	if err != nil {
		return fmt.Errorf("reading the seed project's buckets: %v", err)
	}
	if c.names.Bucket, err = exactlyOne("bucket labelled tackler-role=state", strings.Fields(out),
		fmt.Sprintf("no bucket labelled tackler-role=state in %s", c.s.Project)); err != nil {
		return err
	}
	b := "gs://" + c.names.Bucket
	out, err = c.g.call("storage", "buckets", "describe", b, "--format=value(versioning_enabled)")
	if err != nil {
		return fmt.Errorf("reading the versioning of %s: %v", b, err)
	}
	if !strings.EqualFold(strings.TrimSpace(out), "true") {
		return fmt.Errorf("the state bucket %s keeps no previous versions (versioning is off), so main's states could not be kept: turn versioning on first (docs/cutover.md)", b)
	}
	return nil
}

// checkLocks stops the cut-over when a stage's state is locked: a run of main's is under way or
// crashed holding it.
func (c *cutover) checkLocks() error {
	for _, stage := range StateKeyStages {
		lock := "gs://" + c.names.Bucket + "/" + stage + "/default.tflock"
		locked, err := objectExists(c.g, lock)
		if err != nil {
			return err
		}
		if locked {
			return fmt.Errorf("the state of %s is locked: %s exists (a run of main's under way, or one that crashed); let it finish, or remove the lock once nothing runs (docs/cutover.md)", stage, lock)
		}
	}
	return nil
}

// readState reads main's state of stage, where it exists, through the gcs backend in a
// directory of its own; a state that can't be read stops the cut-over, naming the stage.
func (c *cutover) readState(stage string) error {
	object := "gs://" + c.names.Bucket + "/" + stage + "/default.tfstate"
	generation, there, err := objectGeneration(c.g, object)
	if err != nil || !there {
		return err
	}
	// A stage an earlier run took over reads with its encryption alone and holds the previewed
	// entries: it is never written again, and a preview lists it as already taken over
	// (design.md Decision 6 and Open Questions).
	if c.previewed != nil || c.s.Plan {
		if held, err := c.listAlone(stage, io.Discard); err == nil {
			var want []string
			if c.previewed != nil {
				want = c.previewed.Entries[stage]
			}
			problems := entryProblems(held, want)
			if c.previewed != nil && len(problems) == 0 {
				c.done[stage] = true
				c.taken[stage] = held
				return nil
			}
			if c.s.Plan {
				if c.previewed == nil {
					problems = []string{"no preview recorded"}
				}
				return fmt.Errorf("the state of %s reads with the rebuild's encryption alone, but doesn't hold the entries the preview showed (%s): a run wrote it and stopped before it was read back as previewed; nothing was changed. Check it, restore main's state (its previous version) to take it over again, then run it with PLAN=1 again (docs/cutover.md)",
					stage, strings.Join(problems, ", "))
			}
		}
	}
	if c.generations == nil {
		c.generations = map[string]string{}
	}
	c.generations[stage] = generation
	dir := filepath.Join(c.work, "read", stage)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.tf"), []byte("terraform {\n  backend \"gcs\" {}\n}\n"), 0o600); err != nil {
		return err
	}
	enc := TakeOverEncryption(StateKeyPath(c.s.Project, c.names, stage))
	if _, err := c.tofuIn(dir, stage, enc, c.stdout, "init", "-input=false", "-no-color",
		"-backend-config=bucket="+c.names.Bucket, "-backend-config=prefix="+stage); err != nil {
		return err
	}
	list, err := c.tofuIn(dir, stage, enc, nil, "state", "list")
	if err != nil {
		return err
	}
	c.held[stage] = append(c.held[stage], listed(list)...)
	return nil
}

// listed are the addresses `tofu state list` printed, one a line.
func listed(list string) []string {
	var out []string
	for _, line := range strings.Split(list, "\n") {
		if a := strings.TrimSpace(line); a != "" {
			out = append(out, a)
		}
	}
	return out
}

// tofuIn runs the pinned tofu in dir to read the state of stage with enc, passing its output on
// to stdout when set, and returns that output.
func (c *cutover) tofuIn(dir, stage, enc string, stdout io.Writer, args ...string) (string, error) {
	env := TofuEnvironment(c.environ, c.token, c.s.Project, enc, nil)
	res, err := c.runner.Run(run.Command{Name: c.tofu, Args: args, Dir: dir, Env: env, Stdout: stdout, Stderr: c.stderr})
	if err != nil {
		return "", fmt.Errorf("reading the state of %s: %v", stage, err)
	}
	if res.Code != 0 {
		return "", fmt.Errorf("reading the state of %s: it can be read with neither main's encryption nor the rebuild's (tofu %s exited %d)", stage, args[0], res.Code)
	}
	return res.Stdout, nil
}

// objectGeneration reads the generation of a bucket object, and whether it exists.
func objectGeneration(g gcloud, object string) (string, bool, error) {
	out, err := g.call("storage", "objects", "describe", object, "--format=json")
	var ge gcloudError
	if errors.As(err, &ge) && IsNotFound(ge.stderr) {
		return "", false, nil
	} else if err != nil {
		return "", false, fmt.Errorf("reading %s: %v", object, err)
	}
	var o struct {
		Generation json.Number `json:"generation"`
	}
	if err := json.Unmarshal([]byte(out), &o); err != nil || o.Generation == "" {
		return "", false, fmt.Errorf("reading the generation of %s: %q", object, out)
	}
	return o.Generation.String(), true, nil
}
