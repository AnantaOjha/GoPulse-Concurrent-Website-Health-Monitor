package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"gopulse/models"
	"gopulse/services"
)

const maxRequestBytes = 64 << 10

type monitorRequest struct {
	URLs []string `json:"urls"`
}

type resultResponse struct {
	URL          string `json:"url"`
	StatusCode   int    `json:"statusCode"`
	DurationMS   int64  `json:"durationMs"`
	ErrorMessage string `json:"error,omitempty"`
	Up           bool   `json:"up"`
}

type reportResponse struct {
	Total   int              `json:"total"`
	Up      int              `json:"up"`
	Down    int              `json:"down"`
	Results []resultResponse `json:"results"`
}

// MonitorHandler is the POST /monitor endpoint.
type MonitorHandler struct {
	monitor *services.Monitor
}

// NewMonitorHandler returns the handler that checks the URLs in the JSON body.
func NewMonitorHandler(monitor *services.Monitor) http.Handler {
	return &MonitorHandler{monitor: monitor}
}

// ServeHTTP reads {"urls":[...]}, runs the monitor with the request context, and writes the report.
func (h *MonitorHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if h == nil || h.monitor == nil {
		writeJSON(w, http.StatusInternalServerError, errorResponse{Error: services.ErrNoChecker.Error()})
		return
	}

	urls, err := decodeURLs(w, r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorResponse{Error: err.Error()})
		return
	}

	report, err := h.monitor.Run(r.Context(), urls)
	if err != nil {
		writeJSON(w, statusForRunError(err), errorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, toReportResponse(report))
}

func decodeURLs(w http.ResponseWriter, r *http.Request) ([]string, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request monitorRequest
	if err := decoder.Decode(&request); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return nil, errors.New("request body is too large")
		}
		return nil, errors.New("invalid json")
	}
	if decoder.More() {
		return nil, errors.New("invalid json")
	}
	return request.URLs, nil
}

func statusForRunError(err error) int {
	if errors.Is(err, services.ErrNoURLs) || errors.Is(err, services.ErrTooManyURLs) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

func toReportResponse(report models.Report) reportResponse {
	results := make([]resultResponse, len(report.Results))
	for i, result := range report.Results {
		results[i] = resultResponse{
			URL:          result.URL,
			StatusCode:   result.StatusCode,
			DurationMS:   result.Duration.Milliseconds(),
			ErrorMessage: result.ErrMessage,
			Up:           result.Up,
		}
	}
	return reportResponse{
		Total:   report.Total,
		Up:      report.Up,
		Down:    report.Down,
		Results: results,
	}
}
