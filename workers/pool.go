package workers

import (
	"context"
	"sync"

	"gopulse/models"
)

// Job is one URL for a pool worker, with its place in the caller's list.
type Job struct {
	Index int
	URL   string
}

// CollectWithPool starts workerCount goroutines. Each worker pulls jobs until the
// job channel closes or ctx ends. The worker count is the limit on how many checks
// run at once. Jobs wait in a buffered channel, and the sender stops adding to it
// when ctx ends. A worker blocked inside check returns when ctx is canceled.
// URLs that never reached a worker are passed to check on the caller goroutine.
func CollectWithPool(ctx context.Context, workerCount int, urls []string, check CheckFunc) []models.Result {
	if len(urls) == 0 {
		return []models.Result{}
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if workerCount < 1 {
		workerCount = 1
	}
	if workerCount > len(urls) {
		workerCount = len(urls)
	}

	jobs := make(chan Job, len(urls))
	results := make(chan gatheredResult, len(urls))

	var wg sync.WaitGroup
	wg.Add(workerCount)
	for range workerCount {
		go func() {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case job, ok := <-jobs:
					if !ok {
						return
					}
					results <- gatheredResult{index: job.Index, result: runJob(ctx, job, check)}
				}
			}
		}()
	}

	go func() {
		defer close(jobs)
		for i, rawURL := range urls {
			if ctx.Err() != nil {
				return
			}
			jobs <- Job{Index: i, URL: rawURL}
		}
	}()

	go func() {
		wg.Wait()
		close(results)
	}()

	ordered := make([]models.Result, len(urls))
	seen := make([]bool, len(urls))
	for item := range results {
		ordered[item.index] = item.result
		seen[item.index] = true
	}
	if ctx.Err() != nil {
		for i := range ordered {
			if seen[i] {
				continue
			}
			// check still validates. A bad URL keeps that error when the context has ended.
			ordered[i] = check(ctx, urls[i])
		}
	}
	return ordered
}

// runJob runs one check unless ctx has already ended.
// The select that received the job can win at the same moment as cancellation.
func runJob(ctx context.Context, job Job, check CheckFunc) models.Result {
	if err := ctx.Err(); err != nil {
		result := models.Result{URL: job.URL}
		models.MarkDown(&result, err.Error())
		return result
	}
	return check(ctx, job.URL)
}
