package services

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"gopulse/models"
	"gopulse/workers"
)

const (
	// MaxURLs is the most URLs one monitoring run will accept.
	MaxURLs = 20

	// DefaultWorkers is the pool size Run uses when Workers is below 1.
	DefaultWorkers = 4

	// DefaultTimeout is the deadline prepare adds when Timeout is not set.
	DefaultTimeout = 5 * time.Second
)

var (
	// ErrNoChecker means the monitor was built without a checker.
	ErrNoChecker = errors.New("monitor checker is not configured")

	// ErrNoURLs means the caller passed an empty list.
	ErrNoURLs = errors.New("at least one url is required")

	// ErrTooManyURLs means the list is longer than MaxURLs.
	ErrTooManyURLs = errors.New("too many urls")
)

// Monitor validates URLs and checks them with the shared checker.
type Monitor struct {
	checker *Checker

	// Workers is the number of goroutines Run keeps alive for one call.
	// A value below 1 selects DefaultWorkers. Run starts at most one worker per URL.
	Workers int

	// Timeout is the deadline prepare adds on top of the caller's context.
	// Zero selects DefaultTimeout. A shorter deadline already on the context still wins.
	Timeout time.Duration
}

// NewMonitor stores the checker used for every valid URL.
// A nil checker is left nil. Run reports ErrNoChecker instead of inventing a client.
func NewMonitor(checker *Checker) *Monitor {
	return &Monitor{checker: checker}
}

// Run validates each URL and checks the valid ones with a worker pool.
// The pool size limits how many checks run at once. prepare adds a deadline to
// the caller's context. When that context ends, workers stop taking jobs and a
// check already in flight returns. The report keeps the caller's order.
func (m *Monitor) Run(ctx context.Context, urls []string) (models.Report, error) {
	ctx, cancel, err := m.prepare(ctx, urls)
	if err != nil {
		return models.Report{}, err
	}
	defer cancel()

	ordered := workers.CollectWithPool(ctx, m.poolSize(len(urls)), urls, m.checkOne)
	return models.NewReport(ordered), nil
}

// runSequential checks URLs one after another. Tests use it as the baseline for the pool.
func (m *Monitor) runSequential(ctx context.Context, urls []string) (models.Report, error) {
	ctx, cancel, err := m.prepare(ctx, urls)
	if err != nil {
		return models.Report{}, err
	}
	defer cancel()

	results := make([]models.Result, 0, len(urls))
	for _, rawURL := range urls {
		results = append(results, m.checkOne(ctx, rawURL))
	}
	return models.NewReport(results), nil
}

func (m *Monitor) poolSize(jobs int) int {
	n := m.Workers
	if n < 1 {
		n = DefaultWorkers
	}
	if jobs > 0 && n > jobs {
		n = jobs
	}
	return n
}

// prepare applies the guards shared by Run and RunWithMutex.
// A nil context becomes Background. The returned cancel stops the deadline timer.
func (m *Monitor) prepare(ctx context.Context, urls []string) (context.Context, context.CancelFunc, error) {
	if m == nil || m.checker == nil {
		return nil, nil, ErrNoChecker
	}
	if len(urls) == 0 {
		return nil, nil, ErrNoURLs
	}
	if len(urls) > MaxURLs {
		return nil, nil, ErrTooManyURLs
	}
	if ctx == nil {
		ctx = context.Background()
	}
	timeout := m.Timeout
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	return ctx, cancel, nil
}

// checkOne validates one URL, then performs at most one GET.
// Validation runs before the context check so a bad URL keeps a validation error
// even when the caller has already canceled.
func (m *Monitor) checkOne(ctx context.Context, rawURL string) models.Result {
	result := models.Result{URL: rawURL}
	if err := validateURL(rawURL); err != nil {
		models.MarkDown(&result, err.Error())
		return result
	}
	if err := ctx.Err(); err != nil {
		models.MarkDown(&result, err.Error())
		return result
	}
	return m.checker.Check(ctx, rawURL)
}

func validateURL(rawURL string) error {
	parsed, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return fmt.Errorf("invalid url: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return errors.New("url scheme must be http or https")
	}
	if parsed.Host == "" {
		return errors.New("url host is required")
	}
	return nil
}
