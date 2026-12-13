package healthz

import "net/http"

// HealthzHandler responds to health check requests so that load balancers,
// Docker or Kubernetes probes, and uptime monitors can tell the server is up.
//
// It always replies with status 200 and the body "OK". It does not check
// dependencies such as the database; it only confirms the process is
// accepting HTTP requests. It handles every HTTP method the same way.
func HealthzHandler(w http.ResponseWriter, r *http.Request) {
	// Response headers must be set before WriteHeader is called.
	// Note: the body below is plain text, not JSON.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK) // send status 200
	w.Write([]byte("OK"))        // send the response body
}
