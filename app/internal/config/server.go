package config

import (
	"log"
	"net/http"
	"time"
)

// MustServerConfig creates an HTTP server that serves mux on Config.Port
// and starts listening. It blocks for as long as the server is running.
//
// The server uses these timeouts:
//   - ReadTimeout  10s:  max time to read the full request, including the body.
//   - WriteTimeout 30s:  max time to write the response.
//   - IdleTimeout  120s: max time to keep an idle keep-alive connection open.
//
// If the server fails to start or stops with an error (for example, the
// port is already in use), it logs the error and exits the process.
func MustServerConfig(Config Config, mux *http.ServeMux) {
	srv := &http.Server{
		Handler:      mux,
		Addr:         ":" + Config.Port,
		ReadTimeout:  time.Second * 10,  // limit to read the request
		WriteTimeout: time.Second * 30,  // limit to write the response
		IdleTimeout:  time.Second * 120, // limit for idle keep-alive connections
	}

	log.Printf("Starting server on port %s in %s mode", "Port", Config.Port, "Env", Config.Env)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
}
