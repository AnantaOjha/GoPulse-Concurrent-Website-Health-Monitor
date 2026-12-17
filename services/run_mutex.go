package services

import (
	"context"

	"gopulse/models"
	"gopulse/workers"
)

// RunWithMutex checks every URL in its own goroutine.
// A mutex protects the shared result list. The report matches Run: same guards,
// same per-URL validation, and the same input order.
// Every goroutine is started before any of them returns, so a cancellation is
// observed inside the checks that are already running.
func (m *Monitor) RunWithMutex(ctx context.Context, urls []string) (models.Report, error) {
	ctx, cancel, err := m.prepare(ctx, urls)
	if err != nil {
		return models.Report{}, err
	}
	defer cancel()

	ordered := workers.CollectWithMutex(ctx, urls, m.checkOne)
	return models.NewReport(ordered), nil
}
