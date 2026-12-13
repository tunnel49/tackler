package stage

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/tunnel49/tackler/internal/signinimage"
)

// cloudRunService is the type of the resources whose images Apply pushes.
const cloudRunService = "google_cloud_run_v2_service"

// plannedImages are the images of the Cloud Run services the plan (`tofu show -json`) creates
// or updates.
func plannedImages(plan []byte) ([]string, error) {
	var doc struct {
		ResourceChanges []struct {
			Type   string `json:"type"`
			Change struct {
				Actions []string `json:"actions"`
				After   struct {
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
		return nil, err
	}
	var images []string
	for _, rc := range doc.ResourceChanges {
		if rc.Type != cloudRunService || !slices.Contains(rc.Change.Actions, "create") && !slices.Contains(rc.Change.Actions, "update") {
			continue
		}
		for _, t := range rc.Change.After.Template {
			for _, c := range t.Containers {
				images = append(images, c.Image)
			}
		}
	}
	return images, nil
}

// pushImages pushes the built image to each image the plan deploys, with token, to registry
// when not "" (else to https://<the image's host>).
func pushImages(plan []byte, image signinimage.Layout, registry, token string) error {
	images, err := plannedImages(plan)
	if err != nil {
		return err
	}
	for _, ref := range images {
		host, rest, _ := strings.Cut(ref, "/")
		repository, _, _ := strings.Cut(rest, "@")
		base := registry
		if base == "" {
			base = "https://" + host
		}
		if err := signinimage.Push(image, base, repository, token); err != nil {
			return fmt.Errorf("the image %s can't be pushed: %v", ref, err)
		}
	}
	return nil
}
