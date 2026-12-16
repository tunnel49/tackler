// signin is the sign-in web service: the approver signs in with GitHub and sees the
// organization's installed Apps (openspec web-sign-in, logic in internal/signin).
//
//	signin   (settings from the environment; listens on PORT; on SIGTERM stops taking requests
//	          and revokes every session's token before it exits)
package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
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
		CloudKMSURL:      "https://cloudkms.googleapis.com",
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
	srv := svc.Server(":" + port)
	stop, cancel := signal.NotifyContext(context.Background(), syscall.SIGTERM, os.Interrupt)
	defer cancel()
	closed := make(chan struct{})
	go func() {
		<-stop.Done()
		ctx, done := context.WithTimeout(context.Background(), 5*time.Second)
		defer done()
		srv.Shutdown(ctx) // Cloud Run leaves 10 seconds after SIGTERM: 5 here, at most 4 in Stop
		close(closed)
	}()
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		os.Stderr.WriteString(err.Error() + "\n")
		os.Exit(1)
	}
	<-closed
	svc.Stop()
}
