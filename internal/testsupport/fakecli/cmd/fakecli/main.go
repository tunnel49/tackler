// Command fakecli is the fake program that fakecli.New installs as gcloud and tofu.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/testsupport/fakecli"
)

func main() { os.Exit(fakecli.Main()) }
