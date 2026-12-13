package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/run"
)

// Finding the live object of a create in the rehearsal's plan, and the ID OpenTofu imports it
// with (mapping §1, Import ID; google 8.12.0's importers). A value OpenTofu takes from an object
// that is created too is unknown in the plan, so missing from After: each is then built from
// the names the cut-over found and the address's key, as stage 0's code builds it.

// liveRead is the answer of one read: its output, or that the object isn't there.
type liveRead struct {
	out   string
	found bool
}

// readLive runs a gcloud read once per run; an object not found is not an error.
func (c *cutover) readLive(what string, args ...string) (liveRead, error) {
	return c.readOnce(strings.Join(args, " "), func() (liveRead, error) {
		out, err := c.g.call(args...)
		var ge gcloudError
		if errors.As(err, &ge) && IsNotFound(ge.stderr) {
			return liveRead{}, nil
		} else if err != nil {
			return liveRead{}, fmt.Errorf("reading %s: %v", what, err)
		}
		return liveRead{out: out, found: true}, nil
	})
}

// readDataset reads a BigQuery dataset once per run with the bq CLI (the Cloud SDK's, as Cloud
// Shell has it; gcloud reads datasets only in its alpha group): bq says "Not found: Dataset …",
// on its standard output, when there is none.
func (c *cutover) readDataset(project, dataset string) (liveRead, error) {
	args := []string{"show", "--format=prettyjson", project + ":" + dataset}
	return c.readOnce("bq "+strings.Join(args, " "), func() (liveRead, error) {
		res, err := c.g.r.Run(run.Command{Name: "bq", Args: args, Dir: c.g.dir, Env: c.g.env})
		if err != nil {
			return liveRead{}, fmt.Errorf("reading dataset %s: %v", dataset, err)
		}
		said := strings.TrimSpace(strings.TrimSpace(res.Stdout) + "\n" + strings.TrimSpace(res.Stderr))
		switch {
		case res.Code == 0:
			return liveRead{out: res.Stdout, found: true}, nil
		case strings.Contains(said, "Not found: Dataset"):
			return liveRead{}, nil
		}
		return liveRead{}, fmt.Errorf("reading dataset %s: %s", dataset, said)
	})
}

// readOnce answers the read named line with read, once per run: a read that fails isn't kept.
func (c *cutover) readOnce(line string, read func() (liveRead, error)) (liveRead, error) {
	if r, ok := c.reads[line]; ok {
		return r, nil
	}
	r, err := read()
	if err != nil {
		return liveRead{}, err
	}
	if c.reads == nil {
		c.reads = map[string]liveRead{}
	}
	c.reads[line] = r
	return r, nil
}

// customRoleOf are the grants of stage 0's custom roles, by resource: the role's ID.
var customRoleOf = map[string]string{
	"google_kms_key_ring_iam_member.list_keys":    "tacklerKeyLister",
	"google_kms_key_ring_iam_member.app_import":   "tacklerImportJobs",
	"google_kms_crypto_key_iam_member.app_import": "tacklerKeyImporter",
}

// folderNamed finds the organization's folder named name: its ID, and whether it is live.
func (c *cutover) folderNamed(name string) (string, bool, error) {
	r, err := c.readLive("the folders of organization "+c.s.Org, "resource-manager", "folders", "list", "--organization="+c.s.Org,
		"--filter=displayName="+name, "--format=value(name)")
	if err != nil {
		return "", false, err
	}
	found := strings.Fields(r.out)
	if len(found) == 0 {
		return "", false, nil
	}
	id, err := exactlyOne("folder named "+name, found, "")
	return id, err == nil, err
}

// mainLogsProject is the display name main gave the logs project.
const mainLogsProject = "t49-logs"

// logsProject finds the logs project of stage 0's organization baseline: the project labelled
// tackler-role=audit-logs, or else the one main named t49-logs in folder foundation. Its ID,
// and whether it is live.
func (c *cutover) logsProject() (string, bool, error) {
	r, err := c.readLive("the logs project", "projects", "list", "--filter=labels.tackler-role=audit-logs", "--format=value(projectId)")
	if err != nil {
		return "", false, err
	}
	found := strings.Fields(r.out)
	if len(found) == 0 {
		folder, live, err := c.folderNamed("foundation")
		if err != nil || !live {
			return "", false, err
		}
		if r, err = c.readLive("the projects of "+folder, "projects", "list",
			"--filter=name="+mainLogsProject+" AND parent.id="+strings.TrimPrefix(folder, "folders/"), "--format=value(projectId)"); err != nil {
			return "", false, err
		}
		if found = strings.Fields(r.out); len(found) == 0 {
			return "", false, nil
		}
	}
	id, err := exactlyOne("logs project", found, "")
	if err != nil {
		return "", false, err
	}
	if !logsProjectID.MatchString(id) {
		return "", false, fmt.Errorf("the logs project %s is live, but stage 0 names it t49- and six lowercase letters or digits (random_string.logs), so its first Plan would replace it: nothing was changed (docs/bootstrap.md)", id)
	}
	return id, true, nil
}

// logsProjectID is the ID stage 0 gives the logs project: t49-${random_string.logs.result}.
var logsProjectID = regexp.MustCompile(`^t49-[a-z0-9]{6}$`)

// sinkWriter reads the organization's log sink name: its writer identity, and whether it is live.
func (c *cutover) sinkWriter(name string) (string, bool, error) {
	r, err := c.readLive("log sink "+name, "logging", "sinks", "describe", name, "--organization="+c.s.Org, "--format=value(writerIdentity)")
	return strings.TrimSpace(r.out), r.found, err
}

// account is the email of tackler-<identity> in the seed project.
func (c *cutover) account(identity string) string {
	return "tackler-" + identity + "@" + c.s.Project + ".iam.gserviceaccount.com"
}

// stateKeyOf is the name of the state key of identity's stage ("bootstrap-rw" → stage 0's).
func (c *cutover) stateKeyOf(identity string) string {
	name, _, _ := strings.Cut(identity, "-")
	for _, s := range Stages {
		if s.Name == name {
			return c.names.StateKeys[s.Prefix]
		}
	}
	return ""
}

// liveID finds the live object a planned create would make, and its import ID.
func (c *cutover) liveID(pc PlannedChange) (string, bool, error) {
	resource, key := splitAddress(pc.Address)
	str := func(k string) string { s, _ := pc.After[k].(string); return s }
	or := func(v, otherwise string) string {
		if v != "" {
			return v
		}
		return otherwise
	}
	p := c.s.Project
	ring := KeyRingPath(p, c.names.KeyRing)
	describe := func(what, id string, args ...string) (string, bool, error) {
		r, err := c.readLive(what, args...)
		return id, r.found, err
	}
	switch pc.Type {
	case "google_folder":
		return c.folderNamed(str("display_name"))
	case "google_project":
		id, found, err := c.logsProject()
		return "projects/" + id, found, err
	case "random_string":
		// The logs project's ID is t49-<the string> (random 3.9.1 imports the string itself).
		id, found, err := c.logsProject()
		return strings.TrimPrefix(id, "t49-"), found, err
	case "google_logging_project_bucket_config":
		logs, found, err := c.logsProject()
		if err != nil || !found {
			return "", false, err
		}
		bucket, location := str("bucket_id"), str("location")
		return describe("log bucket "+bucket, "projects/"+logs+"/locations/"+location+"/buckets/"+bucket,
			"logging", "buckets", "describe", bucket, "--location="+location, "--project="+logs, "--format=value(name)")
	case "google_logging_organization_sink":
		sink := str("name")
		_, found, err := c.sinkWriter(sink)
		return "organizations/" + c.s.Org + "/sinks/" + sink, found, err
	case "google_bigquery_dataset":
		logs, found, err := c.logsProject()
		if err != nil || !found {
			return "", false, err
		}
		dataset := str("dataset_id")
		r, err := c.readDataset(logs, dataset)
		return "projects/" + logs + "/datasets/" + dataset, r.found, err
	case "google_org_policy_policy":
		// Only a policy set on the organization is live: a constraint without one has Google's
		// default, which is not an object to import.
		name := str("name")
		r, err := c.readLive("the organization's policies", "org-policies", "list", "--organization="+c.s.Org, "--format=value(name)")
		set := false
		for _, n := range strings.Fields(r.out) {
			set = set || n[strings.LastIndex(n, "/")+1:] == name[strings.LastIndex(name, "/")+1:]
		}
		return name, set, err
	case "google_essential_contacts_contact":
		// The contact whose address is ALERT_EMAIL, which is never printed.
		r, err := c.readLive("the organization's essential contacts", "essential-contacts", "list", "--organization="+c.s.Org, "--format=json")
		if err != nil {
			return "", false, err
		}
		var contacts []struct{ Name, Email string }
		if err := json.Unmarshal([]byte(r.out), &contacts); r.found && err != nil {
			return "", false, fmt.Errorf("reading the organization's essential contacts: not a list of contacts")
		}
		for _, ct := range contacts {
			if strings.EqualFold(ct.Email, c.s.AlertEmail) {
				return ct.Name, true, nil
			}
		}
		return "", false, nil
	case "terraform_data":
		// No live object: OpenTofu's own.
		return "", false, nil
	case "google_storage_bucket_object":
		on := or(str("bucket"), c.names.Bucket) + "/" + str("name")
		return describe("object gs://"+on, on, "storage", "objects", "describe", "gs://"+on, "--format=json")
	case "google_secret_manager_secret":
		secret := str("secret_id")
		return describe("secret "+secret, "projects/"+p+"/secrets/"+secret,
			"secrets", "describe", secret, "--project="+p, "--format=value(name)")
	case "google_project_service":
		project, what := p, "the seed project's services"
		if resource == "google_project_service.logs" {
			// In the logs project, created too: live only if the project is.
			id, found, err := c.logsProject()
			if err != nil || !found {
				return "", false, err
			}
			project, what = id, "the logs project's services"
		}
		r, err := c.readLive(what, "services", "list", "--enabled", "--project="+project, "--format=value(config.name)")
		return project + "/" + str("service"), slices.Contains(strings.Fields(r.out), str("service")), err
	case "google_iam_workload_identity_pool":
		pool := str("workload_identity_pool_id")
		return describe("workload identity pool "+pool, "projects/"+p+"/locations/global/workloadIdentityPools/"+pool,
			"iam", "workload-identity-pools", "describe", pool, "--location=global", "--project="+p, "--format=value(name)")
	case "google_iam_workload_identity_pool_provider":
		pool, provider := str("workload_identity_pool_id"), str("workload_identity_pool_provider_id")
		return describe("workload identity provider "+provider, "projects/"+p+"/locations/global/workloadIdentityPools/"+pool+"/providers/"+provider,
			"iam", "workload-identity-pools", "providers", "describe", provider, "--workload-identity-pool="+pool,
			"--location=global", "--project="+p, "--format=value(name)")
	case "google_kms_key_ring":
		// Found by findKeys, or the cut-over had stopped.
		return ring, true, nil
	case "google_kms_crypto_key":
		// The seven keys were found by label, or the cut-over had stopped.
		name := str("name")
		var found []string
		for _, m := range []map[string]string{c.names.StateKeys, c.names.AppKeys} {
			for _, n := range m {
				found = append(found, n)
			}
		}
		return ring + "/cryptoKeys/" + name, slices.Contains(found, name), nil
	case "google_storage_bucket":
		// Found by its label, or the cut-over had stopped.
		return p + "/" + c.names.Bucket, str("name") == c.names.Bucket, nil
	case "google_project_iam_custom_role":
		role := str("role_id")
		return describe("custom role "+role, "projects/"+p+"/roles/"+role,
			"iam", "roles", "describe", role, "--project="+p, "--format=value(name)")
	case "google_service_account":
		email := str("account_id") + "@" + p + ".iam.gserviceaccount.com"
		return "projects/" + p + "/serviceAccounts/" + email, slices.Contains(c.accounts, email), nil
	}

	// A grant: the object it is on, how to read that object's policy, and the binding.
	identity, _, _ := strings.Cut(key, " ")
	// A role taken from a custom role created too is unknown: stage 0's code names it.
	role := str("role")
	if id, ok := customRoleOf[resource]; ok && role == "" {
		role = "projects/" + p + "/roles/" + id
	}
	b := Binding{Role: role, Member: or(str("member"), "serviceAccount:"+c.account(identity))}
	var on, what string
	var policy []string
	switch pc.Type {
	case "google_billing_account_iam_member":
		on = str("billing_account_id")
		what, policy = "billing account "+on, []string{"billing", "accounts", "get-iam-policy", on}
	case "google_project_iam_member":
		on = str("project")
		if resource == "google_project_iam_member.audit_sink" {
			// On the logs project, to the sink's writer identity, both created too: live only if
			// both are.
			logs, found, err := c.logsProject()
			if err != nil || !found {
				return "", false, err
			}
			writer, found, err := c.sinkWriter("audit-logs")
			if err != nil || !found {
				return "", false, err
			}
			on, b.Member = logs, writer
		}
		what, policy = "project "+on, []string{"projects", "get-iam-policy", on}
	case "google_organization_iam_member":
		on = str("org_id")
		what, policy = "organization "+on, []string{"organizations", "get-iam-policy", on}
	case "google_service_account_iam_member":
		email := c.account(key)
		on = "projects/" + p + "/serviceAccounts/" + email
		what, policy = "service account "+email, []string{"iam", "service-accounts", "get-iam-policy", email, "--project=" + p}
	case "google_secret_manager_secret_iam_member":
		secret := or(str("secret_id"), key)
		secret = secret[strings.LastIndex(secret, "/")+1:]
		on = "projects/" + p + "/secrets/" + secret
		what, policy = "secret "+secret, []string{"secrets", "get-iam-policy", secret, "--project=" + p}
	case "google_folder_iam_member":
		on = str("folder")
		if on == "" {
			// The units folder is created too: its grant is live only if the folder is.
			id, found, err := c.folderNamed("units")
			if err != nil || !found {
				return "", false, err
			}
			on = id
		}
		what, policy = on, []string{"resource-manager", "folders", "get-iam-policy", strings.TrimPrefix(on, "folders/")}
	case "google_kms_key_ring_iam_member":
		on = ring
		what, policy = "key ring "+c.names.KeyRing, []string{"kms", "keyrings", "get-iam-policy", c.names.KeyRing, "--location=" + Location, "--project=" + p}
	case "google_kms_crypto_key_iam_member":
		name := c.stateKeyOf(key)
		if resource != "google_kms_crypto_key_iam_member.state" {
			name = c.names.AppKeys[key]
		}
		on = or(str("crypto_key_id"), ring+"/cryptoKeys/"+name)
		name = on[strings.LastIndex(on, "/")+1:]
		what, policy = "key "+name, []string{"kms", "keys", "get-iam-policy", name, "--keyring=" + c.names.KeyRing, "--location=" + Location, "--project=" + p}
	case "google_storage_bucket_iam_member":
		on = or(str("bucket"), c.names.Bucket)
		what, policy = "bucket "+on, []string{"storage", "buckets", "get-iam-policy", "gs://" + on}
		if conds, _ := pc.After["condition"].([]any); len(conds) == 1 {
			m, _ := conds[0].(map[string]any)
			title, _ := m["title"].(string)
			expr, _ := m["expression"].(string)
			b.Condition = &Condition{Title: title, Expression: expr}
		}
	default:
		return "", false, fmt.Errorf("stage 0's first Plan creates %s, and the cut-over can't look up whether a %s is live, to import it: nothing was changed (docs/bootstrap.md)", pc.Address, pc.Type)
	}
	r, err := c.readLive("the policy of "+what, append(policy, "--format=json")...)
	if err != nil || !r.found {
		return "", false, err
	}
	held, err := parsePolicy(r.out)
	if err != nil {
		return "", false, fmt.Errorf("reading the policy of %s: %v", what, err)
	}
	if !contains(held, b) {
		return "", false, nil
	}
	id := on + " " + b.Role + " " + b.Member
	if b.Condition != nil {
		id += " " + b.Condition.Title
	}
	return id, true, nil
}

// ImportedSettings is state with each random_string that planned creates taking the settings the
// create planned (random 3.9.1's import reads only the string, and sets upper and special true,
// which force a new string where stage 0's code sets them false). A state with no such entry is
// returned unchanged.
func ImportedSettings(state string, planned []PlannedChange) (string, error) {
	settings := map[string]map[string]any{}
	for _, pc := range planned {
		if pc.Type == "random_string" && pc.Kind == Create {
			settings[pc.Address] = pc.After
		}
	}
	if len(settings) == 0 {
		return state, nil
	}
	d := json.NewDecoder(strings.NewReader(state))
	d.UseNumber()
	var doc map[string]any
	if err := d.Decode(&doc); err != nil {
		return "", fmt.Errorf("reading the rehearsal's state: %v", err)
	}
	changed := false
	resources, _ := doc["resources"].([]any)
	for _, r := range resources {
		r, _ := r.(map[string]any)
		if r["mode"] != "managed" || r["type"] != "random_string" {
			continue
		}
		instances, _ := r["instances"].([]any)
		for _, i := range instances {
			i, _ := i.(map[string]any)
			addr := fmt.Sprintf("random_string.%v", r["name"])
			switch k := i["index_key"].(type) {
			case nil:
			case string:
				addr += `["` + k + `"]`
			default:
				addr += fmt.Sprintf("[%v]", k)
			}
			attrs, _ := i["attributes"].(map[string]any)
			for k, v := range settings[addr] {
				if _, held := attrs[k]; held && k != "result" && k != "id" {
					attrs[k] = v
					changed = true
				}
			}
		}
	}
	if !changed {
		return state, nil
	}
	out, err := json.Marshal(doc)
	if err != nil {
		return "", err
	}
	return string(out) + "\n", nil
}
