package sched

import (
	"fmt"
	"sync"
	"testing"

	"sewagepumpcontrol/internal/model"
)

// TestApplyLevelConcurrentRegistration drives dozens of pump-station report
// goroutines through ApplyLevel concurrently. It asserts:
//   - the run does not trip "concurrent map writes" (validated under -race),
//   - every station ends up registered in the dispatch table exactly once,
//   - the snapshot returned by Table() is complete and readable by callers.
func TestApplyLevelConcurrentRegistration(t *testing.T) {
	const stations = 60
	const reportsPerStation = 40

	scheduler := NewScheduler(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}, nil)

	var wg sync.WaitGroup
	// Writers: one goroutine per station, each hammering ApplyLevel.
	for i := 0; i < stations; i++ {
		stationID := fmt.Sprintf("station-%02d", i)
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			for r := 0; r < reportsPerStation; r++ {
				// Vary the level so decideLocked exercises start/stop/hold.
				level := 2.0 + float64(r%5)
				scheduler.ApplyLevel(id, level)
			}
		}(stationID)
	}

	// Readers: continuous snapshot reads while writes are in flight. They must
	// never observe a partially-written map and must not panic.
	stop := make(chan struct{})
	var readers sync.WaitGroup
	for i := 0; i < 8; i++ {
		readers.Add(1)
		go func() {
			defer readers.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				entries := scheduler.Table()
				// A snapshot, once returned, must be self-consistent: every
				// entry carries the station it claims.
				for _, e := range entries {
					if e.StationID == "" {
						t.Error("Table() returned an entry with empty StationID")
						return
					}
				}
				scheduler.Stations()
			}
		}()
	}

	wg.Wait()
	close(stop)
	readers.Wait()

	// Every station must be registered exactly once. Because ApplyLevel writes
	// s.table[stationID] directly under the write lock, no concurrent writer can
	// wholesale-replace the table and drop another station's entry.
	entries := scheduler.Table()
	seen := make(map[string]int, stations)
	for _, e := range entries {
		seen[e.StationID]++
	}
	if len(seen) != stations {
		t.Fatalf("expected %d stations in table, got %d (table=%v)", stations, len(seen), seen)
	}
	for id, count := range seen {
		if count != 1 {
			t.Fatalf("station %s registered %d times, want exactly 1", id, count)
		}
		if _, ok := scheduler.Entry(id); !ok {
			t.Fatalf("Entry(%q) missing after concurrent writes", id)
		}
	}

	// Snapshot is independent of future writes: mutating it must not affect the
	// scheduler's internal table.
	entries[0] = model.DispatchEntry{StationID: "tampered"}
	again := scheduler.Table()
	if len(again) != stations {
		t.Fatalf("table size changed after snapshot tampering: got %d, want %d", len(again), stations)
	}
}

// TestTableSnapshotConsistencyAfterOverwrites confirms that repeated updates to
// the same station do not grow the table or lose other stations — the direct
// keyed write must overwrite-in-place, not append-or-replace.
func TestTableSnapshotConsistencyAfterOverwrites(t *testing.T) {
	scheduler := NewScheduler(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}, nil)
	stations := []string{"a", "b", "c", "d"}
	for _, id := range stations {
		scheduler.ApplyLevel(id, 2.0)
	}

	// Repeatedly re-report station "a"; table size must stay constant.
	for i := 0; i < 100; i++ {
		scheduler.ApplyLevel("a", 4.0)
	}
	entries := scheduler.Table()
	if len(entries) != len(stations) {
		t.Fatalf("expected %d entries, got %d (last one wins dropped others?)", len(stations), len(entries))
	}
	last, ok := scheduler.Entry("a")
	if !ok || last.Level != 4.0 {
		t.Fatalf("station a not current after overwrites: %+v ok=%v", last, ok)
	}
}
