package bootstrap

import "strings"

// What the cut-over does with each entry of main's states: fixed tables from main's frozen code
// (design.md Decision 3 of cutover-takes-over-main; mapping §1).

// Placing is what happens to an entry of main's state.
type Placing int

const (
	// Kept: the rebuild declares the same address.
	Kept Placing = iota
	// Moved to the rebuild's address To.
	Moved
)

// Placement is where an entry of main's state goes.
type Placement struct {
	Placing Placing
	To      string
}

// splitAddress splits a resource address into its resource and its instance key, unquoted
// (`a.b["k"]` → `a.b`, `k`); an address without a key has key "".
func splitAddress(address string) (resource, key string) {
	i := strings.Index(address, `["`)
	if i < 0 || !strings.HasSuffix(address, `"]`) {
		return address, ""
	}
	return address[:i], address[i+2 : len(address)-2]
}

func instance(resource, key string) string { return resource + `["` + key + `"]` }

// mover gives the rebuild's address of a key of main's resource, or false.
type mover func(key string) (string, bool)

// renamed moves every key of main's resource that matches to the rebuild's resource to, with
// the key given by rekey.
func renamed(to string, rekey func(key string) (string, bool)) mover {
	return func(key string) (string, bool) {
		k, ok := rekey(key)
		if !ok {
			return "", false
		}
		return instance(to, k), true
	}
}

// identityIs keeps a key "<identity> <role>" whose identity ends with suffix.
func identityIs(suffix string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		identity, _, _ := strings.Cut(key, " ")
		return key, strings.HasSuffix(identity, suffix)
	}
}

// trimmed drops suffix from a key that has it.
func trimmed(suffix string) func(string) (string, bool) {
	return func(key string) (string, bool) { return strings.CutSuffix(key, suffix) }
}

// moves are main's resources whose entries the rebuild keys differently, per stage.
var moves = map[string]map[string]mover{
	"0-bootstrap": {
		"google_kms_crypto_key_iam_member.app_sign":     renamed("google_kms_crypto_key_iam_member.app_sign", trimmed(" apply")),
		"google_secret_manager_secret_iam_member.gandi": renamed("google_secret_manager_secret_iam_member.gandi", trimmed(" apply")),
		"google_project_iam_member.seed":                renamed("google_project_iam_member.stage", identityIs("-rw")),
		"google_organization_iam_member.roots":          renamed("google_organization_iam_member.stage", identityIs("-rw")),
		"google_folder_iam_member.units":                renamed("google_folder_iam_member.stage", identityIs("-rw")),
		"google_billing_account_iam_member.roots":       renamed("google_billing_account_iam_member.stage", identityIs("-rw")),
	},
	"1-resman": {
		// main: "<unit> rw <role>"; the rebuild: "<unit> <role>".
		"google_folder_iam_member.workloads": renamed("google_folder_iam_member.unit", func(key string) (string, bool) {
			unit, rest, _ := strings.Cut(key, " ")
			role, ok := strings.CutPrefix(rest, "rw ")
			return unit + " " + role, ok
		}),
	},
}

// Place says where the entry at address in main's state of stage goes.
func Place(stage, address string) Placement {
	resource, key := splitAddress(address)
	if m, ok := moves[stage][resource]; ok {
		if to, ok := m(key); ok {
			return Placement{Placing: Moved, To: to}
		}
	}
	return Placement{Placing: Kept}
}
