// Package workers runs website checks concurrently.
// CollectWithPool is the worker pool Monitor.Run uses.
// CollectWithMutex and CollectWithSemaphore stay separate lessons.
package workers

import (
	"context"
	"sync"

	"gopulse/models"
)

// CheckFunc checks one URL. The caller owns validation and HTTP.
type CheckFunc func(context.Context, string) models.Result

type gatheredResult struct {
	index  int
	result models.Result
}

// CollectWithMutex starts one goroutine per URL and appends each result under a mutex.
// Append order follows whichever check finishes first. The returned slice is restored
// to input order with the index stored beside each result.
func CollectWithMutex(ctx context.Context, urls []string, check CheckFunc) []models.Result {
	gathered := make([]gatheredResult, 0, len(urls))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i, rawURL := range urls {
		wg.Add(1)
		go func(index int, rawURL string) {
			defer wg.Done()

			result := check(ctx, rawURL)

			mu.Lock()
			defer mu.Unlock()
			gathered = append(gathered, gatheredResult{index: index, result: result})
		}(i, rawURL)
	}

	wg.Wait()

	ordered := make([]models.Result, len(urls))
	for _, item := range gathered {
		ordered[item.index] = item.result
	}
	return ordered
}
