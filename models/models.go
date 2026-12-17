// Package models holds the data GoPulse passes between packages.
// This package does not make HTTP calls and does not start goroutines.
package models

import "time"

// Target is one website the caller asked to check.
type Target struct {
	URL string
}

// Result is the outcome of checking one URL.
// Up is true only when the caller decides the check succeeded.
type Result struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	ErrMessage string
	Up         bool
}

// Report is the full set of check outcomes plus the up and down counts.
type Report struct {
	Total   int
	Up      int
	Down    int
	Results []Result
}

// MarkUp writes a successful check into the Result the caller owns.
// The pointer is required: assigning to a copy would leave the caller's struct unchanged.
func MarkUp(r *Result, statusCode int, duration time.Duration) {
	if r == nil {
		return
	}
	r.Up = true
	r.StatusCode = statusCode
	r.Duration = duration
	r.ErrMessage = ""
}

// MarkDown writes a failed check into the Result the caller owns.
// Status and duration are cleared so a failed result does not keep stale success data.
func MarkDown(r *Result, message string) {
	if r == nil {
		return
	}
	r.Up = false
	r.StatusCode = 0
	r.Duration = 0
	r.ErrMessage = message
}

// NewReport copies results and counts how many are up and down.
// The copy gives the report its own backing array, so a later edit to the
// caller's slice does not change the report.
func NewReport(results []Result) Report {
	copied := make([]Result, len(results))
	copy(copied, results)

	report := Report{
		Total:   len(copied),
		Results: copied,
	}
	for i := range copied {
		if copied[i].Up {
			report.Up++
		} else {
			report.Down++
		}
	}
	return report
}
