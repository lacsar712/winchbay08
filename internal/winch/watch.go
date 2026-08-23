package winch

import (
	"context"
	"sync/atomic"
	"time"
)

func WatchHold(ctx context.Context, d time.Duration, fired *atomic.Bool) error {
	if d <= 0 {
		return ctx.Err()
	}
	t := time.NewTimer(d)
	defer t.Stop()
	// select, not time.Sleep: an abort on ctx must interrupt the pre-tension
	// window at once, and the cancel path must never write the fired flag.
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		fired.Store(true)
		return nil
	}
}
