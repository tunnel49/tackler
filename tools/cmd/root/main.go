// root — plan, check for drift or apply one OpenTofu root (tools/internal/root).
//
//	go run ./cmd/root plan  0-bootstrap   (from tools/; the workflows run a built binary)
//	go run ./cmd/root drift 0-bootstrap
//	go run ./cmd/root apply 0-bootstrap
//
// Environment: STATE_BUCKET, KEYRING, SEED_PROJECT; REFRESH (state, full or only) for plan;
// IDENTITY=rw for drift in Apply; PLANNED_GENERATION for apply.
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tunnel49/tackler/tools/internal/root"
	"github.com/tunnel49/tackler/tools/internal/run"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: root plan|drift|apply <root>")
		os.Exit(2)
	}
	repo := os.Getenv("GITHUB_WORKSPACE")
	if repo == "" {
		wd, _ := os.Getwd()
		repo = filepath.Dir(wd) // run from tools/
	}
	c := root.Config{
		Mode: os.Args[1], Root: os.Args[2],
		Bucket: os.Getenv("STATE_BUCKET"), KeyRing: os.Getenv("KEYRING"), SeedProject: os.Getenv("SEED_PROJECT"),
		Refresh:           os.Getenv("REFRESH"),
		Writer:            os.Getenv("IDENTITY") == "rw",
		RepoDir:           repo,
		PlannedGeneration: os.Getenv("PLANNED_GENERATION"),
		OutputFile:        os.Getenv("GITHUB_OUTPUT"),
		SummaryFile:       os.Getenv("GITHUB_STEP_SUMMARY"),
		Mask: func(s string) {
			if os.Getenv("GITHUB_ACTIONS") != "" {
				fmt.Println("::add-mask::" + s)
			}
		},
	}
	if err := root.Run(context.Background(), run.Exec{}, c); err != nil {
		var e *root.Error
		if errors.As(err, &e) {
			fmt.Printf("::error title=%s::%s\n", e.Title, e.Msg)
		} else {
			fmt.Printf("::error title=%s::%s\n", c.Root, err)
		}
		os.Exit(1)
	}
}
