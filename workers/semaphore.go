package workers

import (
	"context"

	"gopulse/models"
)

// CollectWithSemaphore starts one goroutine per URL and lets at most limit checks run at once.
// The limit is a buffered channel. Sending a value takes a slot. Receiving it returns the slot.
// Goroutines waiting for a slot also watch ctx, so cancellation does not leave them blocked.
// Results are sent on a channel and placed back in input order by the caller.
func CollectWithSemaphore(ctx context.Context, urls []string, limit int, check CheckFunc) []models.Result {
	if len(urls) == 0 {
		return []models.Result{}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if limit < 1 {
		limit = 1
	}

	slots := make(chan struct{}, limit)
	out := make(chan gatheredResult, len(urls))

	for i, rawURL := range urls {
		go func(index int, rawURL string) {
			out <- gatheredResult{
				index:  index,
				result: checkWithinLimit(ctx, slots, rawURL, check),
			}
		}(i, rawURL)
	}

	ordered := make([]models.Result, len(urls))
	for range urls {
		item := <-out
		ordered[item.index] = item.result
	}
	return ordered
}

// checkWithinLimit takes one slot, runs the check, and always returns the slot.
// A context that is already canceled skips the slot and the check.
func checkWithinLimit(ctx context.Context, slots chan struct{}, rawURL string, check CheckFunc) models.Result {
	if err := ctx.Err(); err != nil {
		return models.Result{URL: rawURL, ErrMessage: err.Error()}
	}

	select {
	case slots <- struct{}{}:
	case <-ctx.Done():
		return models.Result{URL: rawURL, ErrMessage: ctx.Err().Error()}
	}
	defer func() { <-slots }()

	// The context can be canceled in the moment a slot becomes free.
	// Return the slot without starting another check.
	if err := ctx.Err(); err != nil {
		return models.Result{URL: rawURL, ErrMessage: err.Error()}
	}
	return check(ctx, rawURL)
}
