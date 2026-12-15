package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// KeyLister is the custom role stage 0 creates in the seed project for the plan environment
// on the key ring (design.md Decisions 2 and 3).
const KeyLister = "tacklerKeyLister"

// keyListerPermissions are exactly the permissions KeyLister holds: the keys' listing and their
// versions' (missing-app-blocks-only-its-modules, design.md Decision 2).
var keyListerPermissions = []string{"cloudkms.cryptoKeys.list", "cloudkms.cryptoKeyVersions.list"}

// KeyListerRole is the role's full name in project.
func KeyListerRole(project string) string { return "projects/" + project + "/roles/" + KeyLister }

// MissingKeyLister is the stop when the role doesn't exist in project.
func MissingKeyLister(project string) error {
	return fmt.Errorf("custom role %s not found in %s: apply stage 0 first (it creates the role); see docs/bootstrap.md", KeyLister, project)
}

// CheckKeyLister checks `gcloud iam roles describe` output (JSON) for the role: deleted is
// missing, and its permissions must be exactly keyListerPermissions.
func CheckKeyLister(project, describe string) error {
	var role struct {
		Deleted     bool     `json:"deleted"`
		Permissions []string `json:"includedPermissions"`
	}
	if err := json.Unmarshal([]byte(describe), &role); err != nil {
		return fmt.Errorf("reading custom role %s: %v", KeyLister, err)
	}
	if role.Deleted {
		return MissingKeyLister(project)
	}
	var problems []string
	for _, p := range role.Permissions {
		if !slices.Contains(keyListerPermissions, p) {
			problems = append(problems, "it also allows "+p)
		}
	}
	for _, p := range keyListerPermissions {
		if !slices.Contains(role.Permissions, p) {
			problems = append(problems, "it doesn't allow "+p)
		}
	}
	if len(problems) > 0 {
		return errors.New("custom role " + KeyLister + " in " + project + " must allow only " +
			strings.Join(keyListerPermissions, " and ") + ": " + strings.Join(problems, "; "))
	}
	return nil
}
