// console is Tackler's console, served on Cloud Run (openspec/specs/console-sign-in): sign-in
// with GitHub for the approver, the organization's installed Apps, and the sign-in App's
// creation page. Logic in internal/console.
package main

import (
	"os"

	"github.com/tunnel49/tackler/internal/console"
)

func main() {
	os.Exit(console.Main(os.Environ(), os.Stderr))
}
