package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/tunnel49/tackler/internal/run"
)

// handKeysDir holds one Markdown file for each key only a person can make (spec hand-made-keys).
const handKeysDir = "config/keys"

// renewWithin is how long before a key expires the runs start to show it.
const renewWithin = 30 * 24 * time.Hour

// handKey is a key only a person can make, as its file describes it.
type handKey struct {
	name, project string        // the secret that holds it
	stage         string        // the stage that reads it, or ""
	lifetime      time.Duration // how long it lasts, by the choice its steps name; 0 when it never expires
	title, steps  string        // the file's text, with its links filled in
}

var secretForm = regexp.MustCompile(`^projects/([^/]+)/secrets/([^/]+)$`)

// readHandKeys reads the descriptions in root's handKeysDir, in the order of their names; seed is
// the seed project's ID, which a description writes as {seed}.
func readHandKeys(root, seed string) ([]handKey, error) {
	entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(handKeysDir)))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("can't read %s: %w", handKeysDir, err)
	}
	var keys []handKey
	for _, e := range entries {
		path := handKeysDir + "/" + e.Name()
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			return nil, fmt.Errorf("can't read %s: %w", path, err)
		}
		k, err := parseHandKey(string(data), seed)
		if err != nil {
			return nil, fmt.Errorf("%s can't be used: %w", path, err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// parseHandKey reads one description: a head of `name: value` lines between two lines `---`, a
// title and the steps.
func parseHandKey(text, seed string) (handKey, error) {
	head, body, ok := strings.Cut(strings.TrimPrefix(text, "---\n"), "\n---\n")
	if !ok || !strings.HasPrefix(text, "---\n") {
		return handKey{}, errors.New("it has no head between two lines ---")
	}
	fields := map[string]string{}
	for _, line := range strings.Split(head, "\n") {
		name, value, _ := strings.Cut(line, ":")
		fields[name] = strings.TrimSpace(value)
	}
	secret := secretForm.FindStringSubmatch(strings.ReplaceAll(fields["secret"], "{seed}", seed))
	if secret == nil {
		return handKey{}, errors.New("its secret isn't projects/<project>/secrets/<name>")
	}
	// A key that never expires has no lifetime-days; one that is given has to make sense.
	days := 0
	if value, given := fields["lifetime-days"]; given {
		var err error
		if days, err = strconv.Atoi(value); err != nil || days <= 0 {
			return handKey{}, errors.New("its lifetime-days isn't a positive number")
		}
	}
	k := handKey{project: secret[1], name: secret[2], stage: fields["stage"], lifetime: time.Duration(days) * 24 * time.Hour}
	if k.stage != "" && !slices.Contains(stages, k.stage) {
		return handKey{}, errors.New("its stage " + strconv.Quote(k.stage) + " doesn't exist")
	}
	title, steps, _ := strings.Cut(strings.TrimSpace(body), "\n")
	k.title, ok = strings.CutPrefix(title, "# ")
	k.steps = strings.TrimSpace(strings.ReplaceAll(steps, "{versions}",
		"https://console.cloud.google.com/security/secret-manager/secret/"+k.name+"/versions?project="+k.project))
	if !ok || k.steps == "" {
		return handKey{}, errors.New("it needs a title (# ...) and steps under it")
	}
	return k, nil
}

// dueKey is a key to make or renew now, or one that couldn't be looked for.
type dueKey struct {
	handKey
	missing bool
	why     string
	unknown bool // it couldn't be looked for, and why says what stood in the way
}

// refusal finds the name of Google's refusal in gcloud's message, as in PERMISSION_DENIED.
var refusal = regexp.MustCompile(`\b[A-Z]+(_[A-Z]+)+\b`)

// dueKeys are those of keys that have no value or expire soon, told from the state and the age of
// their secrets' versions, never from a value. One whose secret isn't made yet is passed over. What
// stood in the way of looking for one goes whole to log.
func dueKeys(keys []handKey, now time.Time, gcloud func(...string) (run.Result, error), log io.Writer) []dueKey {
	var due []dueKey
	unknown := func(k handKey, why string, err error) {
		fmt.Fprintf(log, "%s: whether it has to be made or renewed can't be told: %s\n", k.title, oneLine(err))
		due = append(due, dueKey{handKey: k, unknown: true, why: why})
	}
	for _, k := range keys {
		// JSON, because the other formats give the times as gcloud's table does, without their zone.
		res, err := gcloud("secrets", "versions", "list", k.name, "--project="+k.project, "--format=json(state,createTime)")
		if err == nil && res.Code != 0 && strings.Contains(res.Stderr, "NOT_FOUND") {
			continue
		}
		if f := res.Failed(err); f != nil {
			why := refusal.FindString(res.Stderr)
			if why == "" {
				why = "gcloud failed"
			}
			unknown(k, why, f)
			continue
		}
		made, found, err := newestEnabled(res.Stdout)
		expires := made.Add(k.lifetime)
		switch {
		case err != nil:
			unknown(k, "gcloud's list can't be read", err)
		case !found:
			due = append(due, dueKey{handKey: k, missing: true, why: "It has no value yet."})
		case k.lifetime > 0 && expires.Sub(now) < renewWithin:
			due = append(due, dueKey{handKey: k, why: "It expires: renew it before " + expires.Format(time.DateOnly) + "."})
		}
	}
	return due
}

// newestEnabled is when the newest enabled version was made, from gcloud's list of the versions,
// and whether there is one.
func newestEnabled(list string) (time.Time, bool, error) {
	var versions []struct {
		State      string    `json:"state"`
		CreateTime time.Time `json:"createTime"`
	}
	if err := json.Unmarshal([]byte(list), &versions); err != nil {
		return time.Time{}, false, err
	}
	var newest time.Time
	found := false
	for _, v := range versions {
		if v.State != "ENABLED" {
			continue
		}
		if found = true; v.CreateTime.After(newest) {
			newest = v.CreateTime
		}
	}
	return newest, found, nil
}

// handKeysSection is the run page section with the steps for the keys in due, and one line for each
// that couldn't be looked for, or "" when there are none.
func handKeysSection(due []dueKey) string {
	var steps, lines strings.Builder
	for _, k := range due {
		if k.unknown {
			fmt.Fprintf(&lines, "Whether %s has to be made or renewed can't be told (%s). The log says more.\n\n", k.title, k.why)
			continue
		}
		fmt.Fprintf(&steps, "### %s\n\n**%s**\n\n%s\n\n", k.title, k.why, k.steps)
	}
	if steps.Len() == 0 {
		return lines.String()
	}
	return lines.String() + "## Keys to make by hand\n\n" + steps.String()
}

// makeFirst is the line for the last section that names the missing keys stage reads, or "".
func makeFirst(stage string, due []dueKey) string {
	var titles []string
	for _, k := range due {
		if k.missing && k.stage == stage {
			titles = append(titles, k.title)
		}
	}
	if len(titles) == 0 {
		return ""
	}
	return "**Before you start Apply, make " + strings.Join(titles, " and ") + "**, with the steps above. Apply changes nothing without it.\n"
}
