package healthz

import (
	"net/http"

	"github.com/Sanchayns6458/ticket-booking-api/internal/response"
)

// HealthzHandler responds to health check requests so that load balancers,
// Docker or Kubernetes probes, and uptime monitors can tell the server is up.
//
// It always replies with status 200. It does not check dependencies such as
// the database; it only confirms the process is accepting HTTP requests.
// It handles every HTTP method the same way.
func HealthzHandler(w http.ResponseWriter, r *http.Request) {
	response.Success(w, http.StatusOK, "OK", nil)
}
