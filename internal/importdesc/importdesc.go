// Package importdesc reads the descriptions of objects to import and checks them as text
// (specs state-maintenance and stage-import, change import-declared-state, design.md
// Decision 1). ci's maintenance rules (internal/citrack), Plan and Apply (internal/stage) use
// the same reading and checks.
//
// A description is a file tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json of a stage
// directory: a JSON object with exactly "to" (one literal resource address), "id" (the import
// ID), "provider" (the provider configuration address as the state writes it),
// "schema_version" and "attributes" (an instance's attributes as OpenTofu's state holds
// them).
//
// API:
//   - Read(root, stage) lists and reads a stage's imports/ directory (Plan and Apply).
//   - ReadAll(root) reads every file under an imports/ directory of root's tofu/ (ci's rules).
//   - CheckPath(p) checks a description's place and name.
//   - Parse(p, data) reads a description's content in the form.
//   - Literal(expr) is the string an id expression writes, when it is one literal string.
//   - Pair(blocks, descs) pairs a stage's import blocks with its descriptions by address; each
//     violation is a *Problem, with its Kind.
//
// Messages name files, addresses and attribute names, never an attribute's value.
package importdesc

import (
	"bytes"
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
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/tunnel49/tackler/internal/planid"
)

// Description is one description: its file's path from the repository's top (slashes), and
// what it says.
type Description struct {
	Path          string
	To            string
	ID            string
	Provider      string
	SchemaVersion int
	// Attributes holds each attribute's JSON value, as the description writes it.
	Attributes map[string]json.RawMessage
}

// place matches a description's path: a stage directory's imports/, a date and a name.
var place = regexp.MustCompile(`^tofu/[0-9]+-[^/]+/imports/([0-9]{4}-[0-9]{2}-[0-9]{2})-[a-z0-9-]+\.json$`)

// CheckPath checks that p, a file's path from the repository's top with slashes, is a
// description's place and name: tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json, a real
// date, a name of lower-case letters, digits and dashes. The error names the file.
func CheckPath(p string) error {
	m := place.FindStringSubmatch(p)
	if m == nil {
		return fmt.Errorf("%s: a description is a file tofu/<n>-<name>/imports/<YYYY-MM-DD>-<name>.json of a stage directory, its name of lower-case letters, digits and dashes; an imports/ directory holds nothing else", p)
	}
	if _, err := time.Parse(time.DateOnly, m[1]); err != nil {
		return fmt.Errorf("%s: the description's date %s is not a real date", p, m[1])
	}
	return nil
}

// ReadAll reads every file under an imports/ directory of root's tofu/ (root the repository's
// top) as Read does, sorted by path: a file not in a description's place is a problem too.
func ReadAll(root string) (descs []Description, problems []error, err error) {
	top := filepath.Join(root, "tofu")
	err = filepath.WalkDir(top, func(fp string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && fp == top {
				return fs.SkipAll
			}
			return err
		}
		if d.IsDir() && d.Name() == ".terraform" {
			return filepath.SkipDir
		}
		rel, err := filepath.Rel(root, fp)
		if err != nil {
			return err
		}
		p := filepath.ToSlash(rel)
		if !d.IsDir() && d.Name() == "imports" {
			problems = append(problems, notADirectory(p))
			return nil
		}
		if d.IsDir() || !slices.Contains(strings.Split(path.Dir(p), "/"), "imports") {
			return nil
		}
		desc, err := readFile(root, p)
		if err != nil {
			problems = append(problems, err)
			return nil
		}
		descs = append(descs, desc)
		return nil
	})
	return descs, problems, err
}

// Read lists and reads the descriptions in the imports/ directory of stage (a stage
// directory's path from root, the repository's top, with slashes, e.g. "tofu/2-project-factory"),
// sorted by path. A file that is not a description in its place and form is a problem, one
// error per file; err is a directory Read can't list.
func Read(root, stage string) (descs []Description, problems []error, err error) {
	dir := path.Join(stage, "imports")
	st, err := os.Lstat(filepath.Join(root, filepath.FromSlash(dir)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	if !st.IsDir() {
		return nil, []error{notADirectory(dir)}, nil
	}
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		p := path.Join(dir, e.Name())
		if e.IsDir() {
			problems = append(problems, fmt.Errorf("%s: an imports/ directory holds only descriptions, no directory", p))
			continue
		}
		desc, err := readFile(root, p)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		descs = append(descs, desc)
	}
	sort.Slice(descs, func(i, j int) bool { return descs[i].Path < descs[j].Path })
	return descs, problems, nil
}

// notADirectory is the problem of an imports/ directory at p (with slashes) that is a link or
// a file.
func notADirectory(p string) error {
	return fmt.Errorf("%s: an imports/ directory is a directory, not a link or a file", p)
}

// readFile reads the description at p (from root, with slashes), checking its place.
func readFile(root, p string) (Description, error) {
	if err := CheckPath(p); err != nil {
		return Description{}, err
	}
	// A link is no description: it could name a file outside the checkout, or a device.
	fp := filepath.Join(root, filepath.FromSlash(p))
	if st, err := os.Lstat(fp); err != nil {
		return Description{}, fmt.Errorf("can't read the description %s: %v", p, err)
	} else if !st.Mode().IsRegular() {
		return Description{}, fmt.Errorf("%s: a description is a regular file, not a link or anything else", p)
	}
	data, err := os.ReadFile(fp)
	if err != nil {
		return Description{}, fmt.Errorf("can't read the description %s: %v", p, err)
	}
	desc, err := Parse(p, data)
	if err != nil {
		return Description{}, fmt.Errorf("can't read the description %s: %v", p, err)
	}
	return desc, nil
}

// keys are a description's keys, each required.
var keys = []string{"to", "id", "provider", "schema_version", "attributes"}

// providerAddress matches a provider configuration address as the state writes it.
var providerAddress = regexp.MustCompile(`^provider\["[^"\\]+"\](\.[A-Za-z_][A-Za-z0-9_-]*)?$`)

// Parse reads data, the content of the description at p (its path from the repository's
// top), in the form: one JSON object with exactly the keys to, id, provider, schema_version
// and attributes. The error says why it is not in the form, never with a value.
func Parse(p string, data []byte) (Description, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	notJSON := func(err error) error {
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			return fmt.Errorf("it is not JSON (at byte %d)", syntax.Offset)
		}
		return errors.New("it is not JSON (it ends too soon)")
	}
	if t, err := dec.Token(); err != nil {
		return Description{}, notJSON(err)
	} else if t != json.Delim('{') {
		return Description{}, errors.New("it is not a JSON object")
	}
	fields := map[string]json.RawMessage{}
	for dec.More() {
		t, err := dec.Token()
		if err != nil {
			return Description{}, notJSON(err)
		}
		key := t.(string)
		if !slices.Contains(keys, key) {
			return Description{}, fmt.Errorf("it has a key %q: a description has exactly the keys %s", key, strings.Join(keys, ", "))
		}
		if _, twice := fields[key]; twice {
			return Description{}, fmt.Errorf("it has the key %q twice", key)
		}
		var v json.RawMessage
		if err := dec.Decode(&v); err != nil {
			return Description{}, notJSON(err)
		}
		fields[key] = v
	}
	if _, err := dec.Token(); err != nil {
		return Description{}, notJSON(err)
	}
	if _, err := dec.Token(); err != io.EOF {
		return Description{}, errors.New("it holds more than one JSON value")
	}
	for _, k := range keys {
		if _, ok := fields[k]; !ok {
			return Description{}, fmt.Errorf("it has no %q: a description has exactly the keys %s", k, strings.Join(keys, ", "))
		}
	}
	d := Description{Path: p}
	// The seal and Apply's settings list the addresses separated by white space.
	if json.Unmarshal(fields["to"], &d.To) == nil && strings.ContainsFunc(d.To, unicode.IsSpace) && !strings.ContainsFunc(d.To, unicode.IsControl) {
		return Description{}, errors.New(`its "to" holds white space: an address with white space can't be imported this way`)
	}
	if json.Unmarshal(fields["to"], &d.To) != nil || !planid.LiteralAddress(d.To) || strings.ContainsFunc(d.To, unicode.IsControl) {
		return Description{}, errors.New(`its "to" is not one literal resource address (no data source, no module alone, no splat, no template, no control character)`)
	}
	// The run pages list each to and id: a control character (a line break) would break out of
	// their Markdown.
	if json.Unmarshal(fields["id"], &d.ID) != nil || d.ID == "" || strings.ContainsFunc(d.ID, unicode.IsControl) {
		return Description{}, errors.New(`its "id" is not a string that isn't empty, without control characters`)
	}
	if json.Unmarshal(fields["provider"], &d.Provider) != nil || !providerAddress.MatchString(d.Provider) {
		return Description{}, errors.New(`its "provider" is not a provider configuration address as the state writes it (provider["<source>"], with .<alias> for an aliased one)`)
	}
	if json.Unmarshal(fields["schema_version"], &d.SchemaVersion) != nil || d.SchemaVersion < 0 {
		return Description{}, errors.New(`its "schema_version" is not a whole number, 0 or more`)
	}
	if json.Unmarshal(fields["attributes"], &d.Attributes) != nil || d.Attributes == nil {
		return Description{}, errors.New(`its "attributes" is not a JSON object`)
	}
	return d, nil
}

// Block is an import block: its file's path from the repository's top (slashes), the line it
// starts on, its to and its id, each as the code writes it (the expression's text, so a
// literal id is a quoted string).
type Block struct {
	File string
	Line int
	To   string
	ID   string
}

// Paired is an import block with its description.
type Paired struct {
	Block       Block
	Description Description
}

// Kind is the kind of a pairing problem.
type Kind int

const (
	// NoDescription is an import block without a description.
	NoDescription Kind = iota + 1
	// NoBlock is a description without an import block.
	NoBlock
	// OtherID is a description whose id is not its block's, or a block whose id is not a
	// literal string.
	OtherID
	// TwoDescriptions is an object with more than one description.
	TwoDescriptions
	// TwoBlocks is an object with more than one import block.
	TwoBlocks
)

// Problem is an import block and description that don't pair: its kind, the address, and the
// blocks and descriptions involved. Its message names files, lines and the address.
type Problem struct {
	Kind         Kind
	To           string
	Blocks       []Block
	Descriptions []Description
	msg          string
}

func (p *Problem) Error() string { return p.msg }

// stageOf is the stage directory (tofu/<n>-<name>) of a path from the repository's top.
func stageOf(p string) string {
	parts := strings.SplitN(p, "/", 3)
	if len(parts) < 2 {
		return p
	}
	return parts[0] + "/" + parts[1]
}

// Pair pairs the import blocks of one stage with its descriptions (design.md Decision 1):
// each block has exactly one description with its to and, as a literal string, its id; each
// description has exactly one block with its to. It returns the pairs, sorted by address,
// and a *Problem for each violation.
func Pair(blocks []Block, descs []Description) (pairs []Paired, problems []error) {
	blocksOf := map[string][]Block{}
	descsOf := map[string][]Description{}
	var addresses []string
	for _, b := range blocks {
		if blocksOf[b.To] == nil && descsOf[b.To] == nil {
			addresses = append(addresses, b.To)
		}
		blocksOf[b.To] = append(blocksOf[b.To], b)
	}
	for _, d := range descs {
		if blocksOf[d.To] == nil && descsOf[d.To] == nil {
			addresses = append(addresses, d.To)
		}
		descsOf[d.To] = append(descsOf[d.To], d)
	}
	sort.Strings(addresses)
	for _, to := range addresses {
		bs, ds := blocksOf[to], descsOf[to]
		problem := func(kind Kind, format string, args ...any) {
			problems = append(problems, &Problem{Kind: kind, To: to, Blocks: bs, Descriptions: ds, msg: fmt.Sprintf(format, args...)})
		}
		switch {
		case len(ds) > 1:
			paths := make([]string, len(ds))
			for i, d := range ds {
				paths[i] = d.Path
			}
			problem(TwoDescriptions, "%s is described more than once, in %s: an object has one description", to, strings.Join(paths, " and "))
			continue
		case len(bs) > 1:
			places := make([]string, len(bs))
			for i, b := range bs {
				places[i] = fmt.Sprintf("%s:%d", b.File, b.Line)
			}
			named := ""
			if len(ds) == 1 {
				named = ds[0].Path + ": "
			}
			problem(TwoBlocks, "%s%s has more than one import block, at %s: an object has one", named, to, strings.Join(places, " and "))
			continue
		case len(ds) == 0:
			b := bs[0]
			problem(NoDescription, "%s:%d: the import block for %s has no description in %s/imports/", b.File, b.Line, to, stageOf(b.File))
			continue
		case len(bs) == 0:
			d := ds[0]
			problem(NoBlock, "%s: the description of %s has no import block in %s/", d.Path, to, stageOf(d.Path))
			continue
		}
		b, d := bs[0], ds[0]
		if id, ok := Literal(b.ID); !ok || id != d.ID {
			why := "its import block's id"
			if !ok {
				why = "its import block's id, which is not a literal string"
			}
			problem(OtherID, "%s: the description of %s has another id than %s at %s:%d", d.Path, to, why, b.File, b.Line)
			continue
		}
		pairs = append(pairs, Paired{Block: b, Description: d})
	}
	return pairs, problems
}

// Literal is the string an id expression writes when it is one literal string, with no
// template.
func Literal(expr string) (string, bool) {
	if !strings.HasPrefix(expr, `"`) || strings.Contains(expr, "${") || strings.Contains(expr, "%{") {
		return "", false
	}
	s, err := strconv.Unquote(expr)
	return s, err == nil
}
