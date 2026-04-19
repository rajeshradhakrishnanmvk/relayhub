package observability

import (
	"encoding/json"
	"net/http"

	"github.com/relayhub/relayhub/internal/backplane"
)

// healthResponse is the JSON response for health check endpoints.
type healthResponse struct {
	Status string `json:"status"`
	Checks map[string]string `json:"checks,omitempty"`
}

// HealthzHandler returns an HTTP handler for the liveness probe.
// Returns 200 if the server process is running.
func HealthzHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(healthResponse{Status: "ok"})
	}
}

// ReadyzHandler returns an HTTP handler for the readiness probe.
// Returns 200 if the server is ready to accept connections.
func ReadyzHandler(bp backplane.Backplane) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		checks := make(map[string]string)

		// Check backplane connectivity
		if bp.IsReady() {
			checks["backplane"] = "ok"
		} else {
			checks["backplane"] = "not ready"
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(healthResponse{
				Status: "not ready",
				Checks: checks,
			})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(healthResponse{
			Status: "ok",
			Checks: checks,
		})
	}
}
