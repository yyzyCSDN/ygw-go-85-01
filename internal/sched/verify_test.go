package sched

import (
	"sync"
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestPumpSchedNoOverwrite(t *testing.T) {
	scheduler := NewScheduler(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}, nil)
	stations := []string{"s1", "s2", "s3", "s4", "s5", "s6", "s7", "s8"}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for _, id := range stations {
		wg.Add(1)
		go func(stationID string) {
			defer wg.Done()
			<-start
			scheduler.ApplyLevel(stationID, 4.0)
		}(id)
	}
	close(start)
	wg.Wait()
	if len(scheduler.Table()) != len(stations) {
		t.Fatalf("dispatch table lost stations: got %d, want %d", len(scheduler.Table()), len(stations))
	}
}
