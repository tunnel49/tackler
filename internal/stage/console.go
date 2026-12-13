package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/tunnel49/tackler/internal/consoleimage"
)

// The console image (openspec/specs/stage-plan, "Stage 0 gets the console image once its image
// repository exists"; design.md Decision 5 of console-sign-in): a stage that declares
// consoleInput gets the built image's digest, CONSOLE_IMAGE, once its state holds the image
// repository, and "" before, so that the service is planned only when the image can be pushed.
const (
	consoleInput      = "console_image"
	consoleSetting    = "CONSOLE_IMAGE"
	consoleRepository = "google_artifact_registry_repository.console"
)

var digestForm = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

// consoleImage is the checked CONSOLE_IMAGE when stage declares console_image, or why it can't
// be used. A stage that doesn't declare it needs none.
func consoleImage(stage string, declared map[string]bool, get func(string) string) (string, string) {
	if !declared[consoleInput] {
		return "", ""
	}
	image := get(consoleSetting)
	if !digestForm.MatchString(image) {
		return "", "stage " + stage + " needs " + consoleSetting + ", the console image's digest (sha256:<64 lowercase hex digits>; build-console sets it), got " + strconv.Quote(image)
	}
	return image, ""
}

// consoleVar is the console_image input the stage gets: the image once the state holds the
// image repository, else empty.
func consoleVar(image string, inState map[string]bool) string {
	if !inState[consoleRepository] {
		image = ""
	}
	return "TF_VAR_" + consoleInput + "=" + image
}

// consoleService is the Cloud Run service's address in stage 0's plans.
const consoleService = "google_cloud_run_v2_service.console[0]"

// PlannedConsoleImage is the image the plan (`tofu show -json` of a saved plan) runs the console
// service from when it creates or changes the service, or "" when it doesn't
// (design.md Decision 6 of console-sign-in).
func PlannedConsoleImage(plan []byte) (string, error) {
	var doc struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Change  struct {
				Actions []string `json:"actions"`
				After   *struct {
					Template []struct {
						Containers []struct {
							Image string `json:"image"`
						} `json:"containers"`
					} `json:"template"`
				} `json:"after"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(plan, &doc); err != nil {
		return "", err
	}
	for _, rc := range doc.ResourceChanges {
		if rc.Address != consoleService || !(slices.Contains(rc.Change.Actions, "create") || slices.Contains(rc.Change.Actions, "update")) {
			continue
		}
		a := rc.Change.After
		if a == nil || len(a.Template) != 1 || len(a.Template[0].Containers) != 1 || a.Template[0].Containers[0].Image == "" {
			return "", errors.New("the plan's " + consoleService + " names no single image")
		}
		return a.Template[0].Containers[0].Image, nil
	}
	return "", nil
}

// pushConsole pushes the job's built image (CONSOLE_IMAGE, in the layout CONSOLE_IMAGE_DIR) to
// the image reference the approved plan names, when it names one, with token; it stops when the
// built image is not the planned one.
func pushConsole(approved []byte, image, layout, token, base string) error {
	ref, err := PlannedConsoleImage(approved)
	if err != nil || ref == "" {
		return err
	}
	_, planned, _ := strings.Cut(ref, "@")
	if planned != image {
		return fmt.Errorf("the approved plan runs the console from %s, but this job built %s (CONSOLE_IMAGE): the code that was planned is not the code checked out here", planned, image)
	}
	if err := consoleimage.Push(layout, ref, token, base); err != nil {
		return fmt.Errorf("the console image can't be pushed to %s: %v", ref, err)
	}
	return nil
}
