package runner

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/Inengs/vitals/internal/check"
	"github.com/Inengs/vitals/internal/config"
)

const (
	defaultWorkers = 4
	defaultTimeout = 5 * time.Second
)

// Run executes configured checks concurrently and returns their results
// in the same order as the original configuration.
func Run(
	ctx context.Context,
	configured []config.ConfiguredCheck,
	workers int,
	timeout time.Duration,
) []check.Result {

	results := make([]check.Result, len(configured))

	if len(configured) == 0 {
		return results
	}

	// Apply default values when none are supplied.
	if workers <= 0 {
		workers = defaultWorkers
	}

	if timeout <= 0 {
		timeout = defaultTimeout
	}

	// Never create more workers than there are checks.
	if workers > len(configured) {
		workers = len(configured)
	}

	// Jobs contain the index of each configured check.
	jobs := make(chan int)

	var wg sync.WaitGroup

	// Start the worker pool.
	for i := 0; i < workers; i++ {
		wg.Add(1)

		go func() {
			defer wg.Done()

			for index := range jobs {
				results[index] = runCheck(
					ctx,
					configured[index],
					index,
					timeout,
				)
			}
		}()
	}

	// Send each check to the worker pool.
	for i := range configured {
		jobs <- i
	}

	// Close the channel to tell workers there are no more jobs.
	close(jobs)

	// Wait until every worker has finished.
	wg.Wait()

	return results
}

// runCheck executes one check with a timeout and panic recovery.
func runCheck(
	ctx context.Context,
	configured config.ConfiguredCheck,
	index int,
	timeout time.Duration,
) (result check.Result) {

	name := fmt.Sprintf("check #%d", index+1)

	// Common per-check fields (label/required/timeout) apply to every type.
	label := check.CommonLabel(configured.Config)
	required := check.CommonRequired(configured.Config)
	if perCheck, ok := check.CommonTimeout(configured.Config); ok {
		timeout = perCheck
	}

	// Recover from panics so one check cannot crash the runner, then apply
	// the common label/required adjustments to whatever result came out.
	defer func() {
		if recovered := recover(); recovered != nil {
			result = check.Result{
				Name:    name,
				Status:  check.Fail,
				Message: fmt.Sprintf("check panicked: %v", recovered),
			}
		}
		if label != "" {
			result.Name = label
		}
		if !required && result.Status == check.Fail {
			result.Status = check.Warn
		}
	}()

	if configured.Check == nil {
		return check.Result{
			Name:    name,
			Status:  check.Fail,
			Message: "check implementation is nil",
		}
	}

	// Create a timeout specifically for this check.
	checkCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	// Execute the check.
	result = configured.Check.Run(checkCtx)

	// Report cancellation or timeout even if the check returned normally.
	if err := checkCtx.Err(); err != nil {
		result.Status = check.Fail
		result.Message = fmt.Sprintf("check stopped: %v", err)
	}

	return result
}
