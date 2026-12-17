package handlers

import "net/http"

type healthResponse struct {
	Status string `json:"status"`
}

// Health reports that this process can serve HTTP.
// It does not check any website. Website results come from POST /monitor.
func Health(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}
