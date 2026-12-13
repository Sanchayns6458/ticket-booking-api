// Package healthz provides the health check endpoint used to confirm
// that the API server is running.
package healthz

import "net/http"

// RegisterHealthzRoutes adds the health check routes to mux.
//
// Routes:
//   - /healthz → HealthzHandler (any HTTP method)
//
// Call it in main, after creating the ServeMux and before starting the server.
func RegisterHealthzRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/healthz", HealthzHandler)
}
