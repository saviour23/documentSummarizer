package api

import "net/http"

// Health reports liveness for load balancers / orchestrators. Equivalent
// to the Python backend's GET /health.
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
