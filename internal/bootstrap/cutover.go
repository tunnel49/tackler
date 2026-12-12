package bootstrap

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// cutoverMain is the cut-over (gcp-bootstrap cutover; change cutover-takes-over-main). It needs
// the new-organization run's settings (spec cutover: "The cut-over needs its settings").
func cutoverMain(environ []string, stdout, stderr io.Writer) int {
	s, err := NewOrgSettingsFrom(environ)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	c := &cutover{s: s, environ: environ, stdout: stdout, stderr: stderr}
	if err := c.run(); err != nil {
		return stopped(stderr, err)
	}
	return 0
}

// cutover is one run of the cut-over.
type cutover struct {
	s              NewOrgSettings
	environ        []string
	stdout, stderr io.Writer

	work string
	tofu string
}

// CutoverWorkDir is the cut-over's work directory for a seed project under home (design.md
// Decision 1 of cutover-takes-over-main).
func CutoverWorkDir(home, project string) string {
	return filepath.Join(WorkDir(home, project), "cutover")
}

func (c *cutover) run() error {
	if c.s.Home == "" {
		return errors.New("HOME is not set: the cut-over keeps its work directory under it")
	}
	pinText, err := os.ReadFile(PinFile)
	if err != nil {
		return fmt.Errorf("run it from the root of a clone of the repository: %v", err)
	}
	pin, err := ParsePin(string(pinText))
	if err != nil {
		return err
	}
	c.work = CutoverWorkDir(c.s.Home, c.s.Project)
	if err := os.MkdirAll(c.work, 0o700); err != nil {
		return err
	}
	if c.tofu, err = InstallTofu(pin, c.s.Releases, c.work); err != nil {
		return err
	}
	return errors.New("the cut-over is not built yet")
}
