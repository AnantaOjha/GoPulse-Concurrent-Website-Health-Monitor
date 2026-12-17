package handlers

import (
	"net/http"

	"gopulse/services"
)

// Routes is the HTTP API.
// GET /health reports process liveness. POST /monitor checks the URLs in the body.
// Any other method receives 405 from the ServeMux.
func Routes(monitor *services.Monitor) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", Health)
	mux.Handle("POST /monitor", NewMonitorHandler(monitor))
	return mux
}
