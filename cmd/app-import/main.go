// app-import imports a GitHub App's private key into Cloud KMS from the one-time code the App
// bootstrap page shows (openspec/specs/app-key-import, logic in internal/appimport).
//
//	app-import   (the code from the manual run's input; settings from the environment)
package main

import (
	"fmt"
	"os"

	"github.com/tunnel49/tackler/internal/appimport"
	"github.com/tunnel49/tackler/internal/run"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: app-import")
		os.Exit(2)
	}
	os.Exit(appimport.Main(run.Exec{}, "", os.Environ(), os.Stdout, os.Stderr))
}
