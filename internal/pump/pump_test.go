package pump

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	"sewagepumpcontrol/internal/model"
)

// alwaysConfirm returns a start function that succeeds for every pump.
func alwaysConfirm() func(string, string) error {
	return func(stationID, pumpID string) error { return nil }
}

// flakyStart returns a start function that fails the named pump for its first
// failTimes invocations and succeeds thereafter. This models a transient
// start error (e.g. a contactor that needs a second attempt).
func flakyStart(failPump string, failTimes int) func(string, string) error {
	var mu sync.Mutex
	counts := make(map[string]int)
	return func(stationID, pumpID string) error {
		mu.Lock()
		counts[pumpID]++
		if pumpID == failPump && counts[pumpID] <= failTimes {
			mu.Unlock()
			return fmt.Errorf("simulated start failure for %s", pumpID)
		}
		mu.Unlock()
		return nil
	}
}

func allRunning(t *testing.T, c *Controller, ids []string) {
	t.Helper()
	for _, id := range ids {
		if got := c.State(id); got != model.PumpRunning {
			t.Fatalf("pump %s state = %s, want running", id, got)
		}
	}
}

func noneRunning(t *testing.T, c *Controller, ids []string) {
	t.Helper()
	for _, id := range ids {
		if got := c.State(id); got == model.PumpRunning {
			t.Fatalf("pump %s state = running, want not running (left half-started)", id)
		}
	}
}

// TestStartBatchSuccess starts the whole batch when every pump starts.
func TestStartBatchSuccess(t *testing.T) {
	c := NewController("s1", []string{"p1", "p2"})
	c.SetStartFn(alwaysConfirm())

	if err := c.StartBatch([]string{"p1", "p2"}); err != nil {
		t.Fatalf("StartBatch: %v", err)
	}
	allRunning(t, c, []string{"p1", "p2"})
}

// TestStartBatchRollbackOnFailure reproduces the reported defect: when the
// second pump fails to start, the first (already started) pump must be rolled
// back rather than left running. The batch must be atomic: all run or none.
func TestStartBatchRollbackOnFailure(t *testing.T) {
	c := NewController("s1", []string{"p1", "p2"})
	c.SetStartFn(flakyStart("p2", 1))

	err := c.StartBatch([]string{"p1", "p2"})
	if err == nil {
		t.Fatal("StartBatch expected error, got nil")
	}
	// No pump may be left running (half-started).
	noneRunning(t, c, []string{"p1", "p2"})
	if got := c.State("p1"); got != model.PumpStopped {
		t.Fatalf("p1 state = %s, want stopped (rolled back)", got)
	}
	if got := c.State("p2"); got != model.PumpIdle {
		t.Fatalf("p2 state = %s, want idle (reverted)", got)
	}
}

// TestStartBatchRetrySucceeds verifies that after a failed attempt leaves the
// pumps rolled back, the same batch can be retried and eventually succeed.
func TestStartBatchRetrySucceeds(t *testing.T) {
	c := NewController("s1", []string{"p1", "p2"})
	c.SetStartFn(flakyStart("p2", 1))

	// First attempt fails and rolls back; the retry should clear the
	// transient error and bring both pumps up.
	if err := c.StartBatchRetry([]string{"p1", "p2"}, 1); err != nil {
		t.Fatalf("StartBatchRetry: %v", err)
	}
	allRunning(t, c, []string{"p1", "p2"})
}

// TestStartBatchRetryExhausted leaves nothing running and surfaces the error
// when retries are exhausted.
func TestStartBatchRetryExhausted(t *testing.T) {
	c := NewController("s1", []string{"p1", "p2"})
	// p2 always fails.
	c.SetStartFn(flakyStart("p2", 100))

	err := c.StartBatchRetry([]string{"p1", "p2"}, 2)
	if err == nil {
		t.Fatal("expected error after retries exhausted, got nil")
	}
	noneRunning(t, c, []string{"p1", "p2"})
}

// TestStartBatchRetryZeroFallsBack verifies maxRetries=0 behaves like a single
// (non-retried) StartBatch: failure rolls back and returns the error.
func TestStartBatchRetryZeroFallsBack(t *testing.T) {
	c := NewController("s1", []string{"p1", "p2"})
	c.SetStartFn(flakyStart("p2", 1))

	if err := c.StartBatchRetry([]string{"p1", "p2"}, 0); err == nil {
		t.Fatal("expected error with maxRetries=0, got nil")
	}
	noneRunning(t, c, []string{"p1", "p2"})
}

// confirmSourceFunc builds a confirm source where confirmedPumps resolve
// (true) and deniedPumps fail confirmation (false), modeling a pump that
// never acknowledges its start. Each call returns a fresh buffered channel so
// the select in awaitConfirmContext resolves immediately.
func confirmSourceFunc(confirmedPumps, deniedPumps []string) func(string) <-chan bool {
	confirm := map[string]bool{}
	for _, id := range confirmedPumps {
		confirm[id] = true
	}
	for _, id := range deniedPumps {
		confirm[id] = false
	}
	return func(pumpID string) <-chan bool {
		ch := make(chan bool, 1)
		ch <- confirm[pumpID]
		return ch
	}
}

// TestStartBatchContextRollback ensures the context variant also rolls back
// the already-started pump when a later pump fails confirmation.
func TestStartBatchContextRollback(t *testing.T) {
	c := NewController("s1", []string{"p1", "p2"})
	c.SetConfirmSource(confirmSourceFunc([]string{"p1"}, []string{"p2"}))

	err := c.StartBatchContext(context.Background(), []string{"p1", "p2"})
	if err == nil {
		t.Fatal("StartBatchContext expected error, got nil")
	}
	noneRunning(t, c, []string{"p1", "p2"})
	if got := c.State("p1"); got != model.PumpStopped {
		t.Fatalf("p1 state = %s, want stopped (rolled back)", got)
	}
	if got := c.State("p2"); got != model.PumpIdle {
		t.Fatalf("p2 state = %s, want idle (reverted)", got)
	}
}

// TestStartBatchContextRetrySucceeds verifies the context variant retries and
// recovers from a transient confirmation failure.
func TestStartBatchContextRetrySucceeds(t *testing.T) {
	c := NewController("s1", []string{"p1", "p2"})

	var mu sync.Mutex
	failP2 := true
	c.SetConfirmSource(func(pumpID string) <-chan bool {
		ch := make(chan bool, 1)
		mu.Lock()
		deny := failP2 && pumpID == "p2"
		mu.Unlock()
		// A denied p2 is reverted to idle on failure, so the retry sees it
		// again. Flip the flag so the next attempt confirms it.
		if deny {
			mu.Lock()
			failP2 = false
			mu.Unlock()
		}
		ch <- !deny
		return ch
	})

	if err := c.StartBatchContextRetry(context.Background(), []string{"p1", "p2"}, 1); err != nil {
		t.Fatalf("StartBatchContextRetry: %v", err)
	}
	allRunning(t, c, []string{"p1", "p2"})
}

// TestStartBatchContextCanceledNotRetried verifies that a canceled context is
// not retried: the batch returns immediately without spinning. A confirm
// source that never sends forces the select onto ctx.Done(), so the first
// pump fails (nothing started) and the canceled batch is reported, not retried.
func TestStartBatchContextCanceledNotRetried(t *testing.T) {
	c := NewController("s1", []string{"p1", "p2"})

	var calls int
	var mu sync.Mutex
	c.SetConfirmSource(func(pumpID string) <-chan bool {
		mu.Lock()
		calls++
		mu.Unlock()
		return make(chan bool) // never sends; select falls through to ctx.Done()
	})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := c.StartBatchContextRetry(ctx, []string{"p1", "p2"}, 3)
	if err == nil {
		t.Fatal("expected error on canceled context, got nil")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	mu.Lock()
	total := calls
	mu.Unlock()
	if total > len([]string{"p1", "p2"}) {
		t.Fatalf("canceled batch was retried: %d confirm calls", total)
	}
}
