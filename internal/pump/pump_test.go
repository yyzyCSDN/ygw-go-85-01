package pump

import (
	"context"
	"errors"
	"testing"
	"time"

	"sewagepumpcontrol/internal/model"
)

// blockingConfirmSource returns a confirm source that never sends on the
// channel, so the only way out of awaitConfirmContext is ctx cancellation or
// the timeout firing.
func blockingConfirmSource() func(pumpID string) <-chan bool {
	return func(pumpID string) <-chan bool {
		ch := make(chan bool)
		return ch
	}
}

// TestStartWithContextCancelRevertsPump verifies that canceling the parent
// start context propagates into the level-confirmation wait, unblocks it, and
// reverts the pump to PumpIdle so the start can be retried. Before the fix the
// wait was derived from context.Background() and cancellation never reached
// it, leaving the pump stuck in PumpStarting until the timeout elapsed.
func TestStartWithContextCancelRevertsPump(t *testing.T) {
	controller := NewController("station-a", []string{"p1"})
	controller.SetConfirmSource(blockingConfirmSource())
	controller.confirmTimeout = 30 * time.Second

	ctx, cancel := context.WithCancel(context.Background())

	startErr := make(chan error, 1)
	go func() {
		startErr <- controller.StartBatchContext(ctx, []string{"p1"})
	}()

	// Give the start a moment to transition the pump to PumpStarting.
	if !waitForState(controller, "p1", model.PumpStarting, time.Second) {
		t.Fatal("pump never reached PumpStarting before cancel")
	}

	cancel()

	select {
	case err := <-startErr:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("expected context.Canceled, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("StartBatchContext did not return after cancel")
	}

	// The pump must be back in an idle-ish state so a retry is possible.
	// PumpStarting would block a retry (invalid transition), which is the bug.
	if state := controller.State("p1"); state == model.PumpStarting {
		t.Fatalf("pump still PumpStarting after cancel; cannot retry (state=%s)", state)
	}
}

// TestStartWithContextRetryAfterCancel ensures a fresh start succeeds after a
// previous attempt was canceled and reverted.
func TestStartWithContextRetryAfterCancel(t *testing.T) {
	controller := NewController("station-a", []string{"p1"})
	controller.SetConfirmSource(blockingConfirmSource())
	controller.confirmTimeout = 30 * time.Second

	ctx, cancel := context.WithCancel(context.Background())
	startErr := make(chan error, 1)
	go func() {
		startErr <- controller.StartBatchContext(ctx, []string{"p1"})
	}()
	if !waitForState(controller, "p1", model.PumpStarting, time.Second) {
		t.Fatal("pump never reached PumpStarting before cancel")
	}
	cancel()
	if err := <-startErr; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}

	// Retry with a confirm source that immediately confirms: it should succeed.
	controller.SetConfirmSource(func(pumpID string) <-chan bool {
		ch := make(chan bool, 1)
		ch <- true
		return ch
	})
	if err := controller.Start("p1"); err != nil {
		t.Fatalf("retry start failed: %v", err)
	}
	if state := controller.State("p1"); state != model.PumpRunning {
		t.Fatalf("pump not running after retry; state=%s", state)
	}
}

func waitForState(c *Controller, pumpID string, want model.PumpState, maxWait time.Duration) bool {
	deadline := time.Now().Add(maxWait)
	for {
		if c.State(pumpID) == want {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(10 * time.Millisecond)
	}
}
