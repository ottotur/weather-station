// Package scheduler runs independent periodic refreshes without queuing overlaps.
package scheduler

import (
	"context"
	"time"
)

// NewTicker creates the production ticker used by Run.
func NewTicker(interval time.Duration) (<-chan time.Time, func()) {
	ticker := time.NewTicker(interval)
	return ticker.C, ticker.Stop
}

// Run starts one refresh immediately and skips ticks while it is still running.
// The ticker factory makes scheduling deterministic in tests.
func Run(ctx context.Context, interval time.Duration, refresh func(context.Context), newTicker func(time.Duration) (<-chan time.Time, func())) {
	ticks, stop := newTicker(interval)
	defer stop()
	active := make(chan struct{}, 1)
	start := func() {
		select {
		case active <- struct{}{}:
			go func() {
				defer func() { <-active }()
				refresh(ctx)
			}()
		default:
			// Skip ticks while a fetch is running instead of queuing a retry.
		}
	}
	start()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticks:
			start()
		}
	}
}
