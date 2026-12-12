package bootstrap

import (
	"errors"
	"io"
)

// cutoverMain is the cut-over (gcp-bootstrap cutover; change cutover-takes-over-main).
func cutoverMain(environ []string, stdout, stderr io.Writer) int {
	return stopped(stderr, errors.New("the cut-over is not built yet"))
}
