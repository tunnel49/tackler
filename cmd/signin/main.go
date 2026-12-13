// signin is the sign-in web service: the approver signs in with GitHub and sees the
// organization's installed Apps (openspec web-sign-in, logic in internal/signin).
//
//	signin   (settings from the environment; listens on PORT)
package main

import (
	"net/http"
	"os"
	"time"

	"github.com/tunnel49/tackler/internal/signin"
)

func main() {
	svc, err := signin.New(signin.Config{
		Env:              os.Environ(),
		GitHubURL:        "https://github.com",
		GitHubAPIURL:     "https://api.github.com",
		MetadataURL:      "http://metadata.google.internal",
		SecretManagerURL: "https://secretmanager.googleapis.com",
		Log:              os.Stderr,
	})
	if err != nil {
		os.Exit(1)
	}
	go func() {
		for range time.Tick(time.Minute) {
			svc.Sweep()
		}
	}()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	if err := http.ListenAndServe(":"+port, svc); err != nil {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
}
