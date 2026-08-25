package pump

import (
	"context"
	"time"
)

func awaitConfirm(source func(pumpID string) <-chan bool, pumpID string, timeout time.Duration) (confirmed bool, timedOut bool) {
	if source == nil {
		return true, false
	}
	channel := source(pumpID)
	if channel == nil {
		return true, false
	}
	return waitWithTimeout(channel, timeout)
}

func waitWithTimeout(channel <-chan bool, timeout time.Duration) (confirmed bool, timedOut bool) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	select {
	case value, open := <-channel:
		if !open {
			return false, true
		}
		return value, false
	case <-ctx.Done():
		return false, true
	}
}


func awaitConfirmContext(ctx context.Context, source func(pumpID string) <-chan bool, pumpID string) (bool, bool) {
	if source == nil {
		return true, false
	}
	channel := source(pumpID)
	if channel == nil {
		return true, false
	}
	select {
	case value, open := <-channel:
		if !open {
			return false, true
		}
		return value, false
	case <-ctx.Done():
		return false, true
	}
}


func deriveTimeoutContext(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	if timeout <= 0 {
		timeout = 6 * time.Second
	}
	return context.WithTimeout(ctx, timeout)
}
