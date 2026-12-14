package signin

import (
	"net/http"
	"time"
)

// Server is the HTTP server for the service on addr, with limits on reading, writing and idle
// connections (design.md Decision 5 of signin-review-fixes). Writing may take 60 seconds: the
// longest request, the callback, makes five calls of at most 10 seconds each.
func (s *Service) Server(addr string) *http.Server {
	return &http.Server{
		Addr:              addr,
		Handler:           s,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    16 << 10,
	}
}
