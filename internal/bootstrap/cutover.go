package bootstrap

import (
	"errors"
	"fmt"
	"io"
)

// cutoverMain is the cut-over (gcp-bootstrap cutover; change cutover-takes-over-main). It needs
// the new-organization run's settings (spec cutover: "The cut-over needs its settings").
func cutoverMain(environ []string, stdout, stderr io.Writer) int {
	if _, err := NewOrgSettingsFrom(environ); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return stopped(stderr, errors.New("the cut-over is not built yet"))
}
