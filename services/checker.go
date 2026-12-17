// Package services checks websites and builds a monitoring report.
// checker.go checks one URL. It does not start goroutines.
package services

import (
	"context"
	"io"
	"net/http"
	"time"

	"gopulse/models"
)

// maxBodyBytes is how much of a response body we read before discarding the rest.
// The status line is the health signal. A small read lets the client reuse the connection.
const maxBodyBytes = 4096

// Checker performs one HTTP GET at a time using a shared client.
// The client pointer is shared so every check uses the same connection pool.
type Checker struct {
	client *http.Client
}

// NewChecker stores the client used for every check.
// A nil client is replaced with a default client so Check cannot panic on a missing pointer.
// Deadlines come from the context passed to Check, not from Client.Timeout.
func NewChecker(client *http.Client) *Checker {
	if client == nil {
		client = &http.Client{}
	}
	return &Checker{client: client}
}

// Check sends one GET and returns the outcome by value.
// A 2xx status is up. Any other completed response is down and keeps its status code.
// A request that never completes is down, with status 0 and the error text set.
func (c *Checker) Check(ctx context.Context, rawURL string) models.Result {
	result := models.Result{URL: rawURL}

	if c == nil || c.client == nil {
		models.MarkDown(&result, "http client is not configured")
		return result
	}
	if ctx == nil {
		ctx = context.Background()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		models.MarkDown(&result, err.Error())
		return result
	}

	start := time.Now()
	resp, err := c.client.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		markFailed(&result, 0, elapsed, err.Error())
		return result
	}
	defer resp.Body.Close()

	// The body must be consumed for the shared client to reuse the TCP connection.
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxBodyBytes))

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		models.MarkUp(&result, resp.StatusCode, elapsed)
		return result
	}

	markFailed(&result, resp.StatusCode, elapsed, resp.Status)
	return result
}

// markFailed writes a down result through the caller's pointer.
// Status and duration are kept. models.MarkDown clears both, so it stays
// reserved for a failure that has no response and no measured time.
func markFailed(r *models.Result, statusCode int, duration time.Duration, message string) {
	if r == nil {
		return
	}
	r.Up = false
	r.StatusCode = statusCode
	r.Duration = duration
	r.ErrMessage = message
}
