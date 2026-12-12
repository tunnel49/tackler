package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

// KeyLister is the custom role stage 0 creates in the seed project for the plan environment
// on the key ring, and the one permission it may hold (design.md Decisions 2 and 3).
const (
	KeyLister           = "tacklerKeyLister"
	keyListerPermission = "cloudkms.cryptoKeys.list"
)

// KeyListerRole is the role's full name in project.
func KeyListerRole(project string) string { return "projects/" + project + "/roles/" + KeyLister }

// MissingKeyLister is the stop when the role doesn't exist in project.
func MissingKeyLister(project string) error {
	return fmt.Errorf("custom role %s not found in %s: apply stage 0 first (it creates the role); see docs/bootstrap.md", KeyLister, project)
}

// CheckKeyLister checks `gcloud iam roles describe` output (JSON) for the role: deleted is
// missing, and its permissions must be exactly cloudkms.cryptoKeys.list.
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
	listed := false
	for _, p := range role.Permissions {
		if p == keyListerPermission {
			listed = true
			continue
		}
		problems = append(problems, "it also allows "+p)
	}
	if !listed {
		problems = append(problems, "it doesn't allow "+keyListerPermission)
	}
	if len(problems) > 0 {
		return errors.New("custom role " + KeyLister + " in " + project + " must allow only " + keyListerPermission +
			": " + strings.Join(problems, "; "))
	}
	return nil
}
