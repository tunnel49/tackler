package stage

import (
	"regexp"
	"strconv"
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
