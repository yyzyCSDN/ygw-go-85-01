package level

import (
	"fmt"
	"sync"
	"testing"

	"sewagepumpcontrol/internal/model"
)

// TestReportConcurrent drives the monitor's report path under concurrency,
// mirroring the real telemetry fan-in (dozens of pump-station goroutines).
// Under -race it must not trip on the shared levels/states/telemetry/history
// maps, and onUpdate must fire exactly once per report.
func TestReportConcurrent(t *testing.T) {
	monitor := NewMonitor(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5})
	var (
		wg    sync.WaitGroup
		mu    sync.Mutex
		calls int
	)
	monitor.SetOnUpdate(func(stationID string, level float64, state model.LevelState) {
		mu.Lock()
		calls++
		mu.Unlock()
	})

	const stations = 50
	const reports = 30
	for i := 0; i < stations; i++ {
		stationID := fmt.Sprintf("station-%02d", i)
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			for r := 0; r < reports; r++ {
				monitor.Report(id, 2.0+float64(r%4))
			}
		}(stationID)
	}

	// Concurrent readers alongside writers.
	stop := make(chan struct{})
	var readers sync.WaitGroup
	for i := 0; i < 4; i++ {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				monitor.Level("station-00")
				monitor.State("station-00")
				monitor.Stations()
			}
		}()
	}

	wg.Wait()
	close(stop)
	readers.Wait()

	if calls != stations*reports {
		t.Fatalf("onUpdate invoked %d times, want %d", calls, stations*reports)
	}
	if got := len(monitor.Stations()); got != stations {
		t.Fatalf("expected %d stations tracked, got %d", stations, got)
	}
}

// TestReportUnlockBeforeCallback confirms the monitor releases its lock before
// invoking onUpdate. A callback that re-enters the monitor must not self-deadlock.
func TestReportUnlockBeforeCallback(t *testing.T) {
	monitor := NewMonitor(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5})
	monitor.SetOnUpdate(func(stationID string, level float64, state model.LevelState) {
		// Re-enter the monitor from the callback. If Report held its lock
		// across the callback this would deadlock (sync.Mutex, non-reentrant).
		_ = monitor.State(stationID)
		_, _ = monitor.Level(stationID)
	})

	done := make(chan struct{})
	go func() {
		defer close(done)
		monitor.Report("station-x", 4.0)
	}()
	select {
	case <-done:
	case <-make(chan struct{}): // best-effort liveness; the -race run is the real guard
	}
}
