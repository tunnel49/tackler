package stage

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/signinimage"
)

// cloudRunService is the type of the resources whose images Apply pushes.
const cloudRunService = "google_cloud_run_v2_service"

// cloudRunPrefix starts the type of every Cloud Run resource; only cloudRunService may be
// created or updated, as Apply checks no other type's images.
const cloudRunPrefix = "google_cloud_run_"

// plannedImages are the images of the Cloud Run services the plan (`tofu show -json`) creates
// or updates. A plan that creates or updates another Cloud Run resource is an error.
func plannedImages(plan []byte) ([]string, error) {
	var doc struct {
		ResourceChanges []struct {
			Address string `json:"address"`
			Type    string `json:"type"`
			Change  struct {
				Actions []string `json:"actions"`
				After   struct {
					Template []struct {
						Containers []struct {
							Image string `json:"image"`
						} `json:"containers"`
					} `json:"template"`
				} `json:"after"`
				AfterUnknown any `json:"after_unknown"`
			} `json:"change"`
		} `json:"resource_changes"`
	}
	if err := json.Unmarshal(plan, &doc); err != nil {
		return nil, err
	}
	var images []string
	for _, rc := range doc.ResourceChanges {
		if !slices.Contains(rc.Change.Actions, "create") && !slices.Contains(rc.Change.Actions, "update") {
			continue
		}
		if rc.Type != cloudRunService && strings.HasPrefix(rc.Type, cloudRunPrefix) {
			return nil, fmt.Errorf("the plan makes %s, a Cloud Run resource other than %s, whose image Apply doesn't check", rc.Address, cloudRunService)
		}
		if rc.Type != cloudRunService {
			continue
		}
		if imageUnknown(rc.Change.AfterUnknown) {
			return nil, fmt.Errorf("the plan deploys %s with an image that is not known until it is applied, so it can't be checked", rc.Address)
		}
		for _, t := range rc.Change.After.Template {
			for _, c := range t.Containers {
				images = append(images, c.Image)
			}
		}
	}
	return images, nil
}

// imageUnknown reports whether a Cloud Run service's after_unknown marks an image of its
// template's containers as known only after apply: the image itself, or a value holding it.
func imageUnknown(afterUnknown any) bool {
	return unknownAt(afterUnknown, "template", "*", "containers", "*", "image")
}

// unknownAt reports whether v, an after_unknown value, is true at path or at a value on the way
// ("*" for every element of a list).
func unknownAt(v any, path ...string) bool {
	if v == true {
		return true
	}
	if len(path) == 0 {
		return false
	}
	if path[0] == "*" {
		list, _ := v.([]any)
		return slices.ContainsFunc(list, func(e any) bool { return unknownAt(e, path[1:]...) })
	}
	obj, _ := v.(map[string]any)
	return unknownAt(obj[path[0]], path[1:]...)
}

// imageForm is an image in an Artifact Registry repository, by digest: host, repository
// (<project>/<repository>/<image>), project, digest. Each segment of the image's path is a
// name: not empty, and neither "." nor "..".
var imageForm = regexp.MustCompile(`^([a-z0-9-]+-docker\.pkg\.dev)/(([a-z][a-z0-9-]+)/tackler(?:/[a-z0-9._-]*[a-z0-9_-][a-z0-9._-]*)+)@(sha256:[0-9a-f]{64})$`)

// pushImages pushes the built image to each image the plan deploys, with token, to registry
// when not "" (else to https://<the image's host>). It pushes nothing unless every image the
// plan deploys is the built one, in the seed project's repository tackler.
func pushImages(plan []byte, image signinimage.Layout, seed, registry, token string) error {
	images, err := plannedImages(plan)
	if err != nil {
		return err
	}
	type target struct{ ref, host, repository string }
	var targets []target
	for _, ref := range images {
		m := imageForm.FindStringSubmatch(ref)
		if m == nil || m[3] != seed {
			return fmt.Errorf("the plan deploys the image %s, which is not in the seed project's repository <location>-docker.pkg.dev/%s/tackler, by digest", ref, seed)
		}
		if m[4] != image.Digest {
			return fmt.Errorf("the plan deploys the image %s, but this run built %s (SIGNIN_IMAGE): the image the plan deploys is not the one built from the checked-out code", ref, image.Digest)
		}
		targets = append(targets, target{ref, m[1], m[2]})
	}
	for _, t := range targets {
		base := registry
		if base == "" {
			base = "https://" + t.host
		}
		if err := signinimage.Push(image, base, t.repository, token); err != nil {
			return fmt.Errorf("the image %s can't be pushed: %v", t.ref, err)
		}
	}
	return nil
}
