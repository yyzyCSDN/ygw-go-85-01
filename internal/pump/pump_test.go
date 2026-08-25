package pump

import (
	"sync"
	"testing"

	"sewagepumpcontrol/internal/model"
)

// TestControllerConcurrentStartStopRace exercises the controller from many
// concurrent goroutines doing start, stop and batch start against the same
// station, plus concurrent snapshot readers.
//
// Before the fix, Start/Stop/startWithContext/Pumps read and wrote pump.State
// without ever acquiring the controller's mutex, so:
//   - the race detector reports a data race on pump.State;
//   - a late markRunning could clobber a concurrent Stop (PumpStopped -> PumpRunning),
//     i.e. "该停没停";
//   - two starts could both flip PumpStarting and both commit, "启停来回抖".
//
// With the controller lock held across each action, at most one goroutine
// mutates state at a time, so the state machine stays consistent.
func TestControllerConcurrentStartStopRace(t *testing.T) {
	const pumpA, pumpB = "p1", "p2"
	c := NewController("station-a", []string{pumpA, pumpB})
	// confirmSource is nil here; awaitConfirm returns (true, false) immediately,
	// so Start is non-blocking and every mutation path is stressed densely.

	const writers = 8
	const iterations = 300

	var wg sync.WaitGroup
	wg.Add(writers)

	for i := 0; i < writers; i++ {
		i := i
		go func() {
			defer wg.Done()
			for n := 0; n < iterations; n++ {
				target := pumpA
				if (n+i)%2 == 0 {
					target = pumpB
				}
				switch (n + i) % 4 {
				case 0:
					_ = c.Start(target)
				case 1:
					_ = c.Stop(target)
				case 2:
					_ = c.StartBatch([]string{pumpA, pumpB})
				case 3:
					_ = c.StartBatch([]string{target, pumpA})
				}
			}
		}()
	}

	// Concurrent readers: must not race with writers and must never observe an
	// out-of-range state (the symptom of a torn write).
	stop := make(chan struct{})
	var readerWG sync.WaitGroup
	readerWG.Add(1)
	go func() {
		defer readerWG.Done()
		for {
			select {
			case <-stop:
				return
			default:
				for _, p := range c.Pumps() {
					if !p.State.Valid() {
						t.Errorf("invalid pump state observed: %d", p.State)
						return
					}
				}
				if s := c.State(pumpA); !s.Valid() {
					t.Errorf("invalid state for %s: %d", pumpA, s)
					return
				}
				if _, err := c.Get(pumpB); err != nil {
					t.Errorf("get %s: %v", pumpB, err)
					return
				}
			}
		}
	}()

	wg.Wait()
	close(stop)
	readerWG.Wait()

	// After the churn settles every pump must be in a valid state.
	for _, p := range c.Pumps() {
		if !p.State.Valid() {
			t.Fatalf("pump %s left in invalid state %d", p.ID, p.State)
		}
	}
}

// TestStopDoesNotClobberRunning verifies the core invariant behind the bug:
// a Stop must always be able to take a Running pump down to Stopped, and a
// Start must never silently leave a pump Running when Stop has been called.
// Because Stop and Start are now mutually exclusive under the controller
// lock, the final state reflects whichever action executed last.
func TestStopDoesNotClobberRunning(t *testing.T) {
	c := NewController("station-a", []string{"p1"})

	if err := c.Start("p1"); err != nil {
		t.Fatalf("start: %v", err)
	}
	if got := c.State("p1"); got != model.PumpRunning {
		t.Fatalf("after start state = %s, want running", got)
	}

	// A stop after a committed start must stick.
	if err := c.Stop("p1"); err != nil {
		t.Fatalf("stop after running: %v", err)
	}
	if got := c.State("p1"); got != model.PumpStopped {
		t.Fatalf("after stop state = %s, want stopped", got)
	}

	// Re-starting from Stopped then stopping again must be consistent.
	if err := c.Start("p1"); err != nil {
		t.Fatalf("re-start: %v", err)
	}
	if err := c.Stop("p1"); err != nil {
		t.Fatalf("re-stop: %v", err)
	}
	if got := c.State("p1"); got != model.PumpStopped {
		t.Fatalf("after re-stop state = %s, want stopped", got)
	}
}
