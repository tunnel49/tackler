package console

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"time"
)

// Main serves the console on PORT (Cloud Run sets it; 8080 when unset) until the server fails,
// logging to log, and returns the exit code.
func Main(env []string, log io.Writer) int {
	h, err := Handler(env, log, time.Now)
	if err != nil {
		fmt.Fprintln(log, "the console can't start: "+err.Error())
		return 1
	}
	port := lookup(env)("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{Addr: net.JoinHostPort("", port), Handler: h,
		ReadHeaderTimeout: 10 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 40 * time.Second,
		IdleTimeout: time.Minute, MaxHeaderBytes: 16 << 10}
	fmt.Fprintln(log, "console listening on port "+port)
	err = srv.ListenAndServe()
	fmt.Fprintln(log, "the console stopped: "+err.Error())
	return 1
}
