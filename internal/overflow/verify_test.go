package overflow

import (
	"testing"

	"sewagepumpcontrol/internal/model"
	"sewagepumpcontrol/internal/sched"
)

func TestOverflowExcludesPump(t *testing.T) {
	scheduler := sched.NewScheduler(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}, nil)
	detector := NewDetector(4.5, scheduler)
	detector.Check("s1", 5.0)
	scheduler.ApplyLevel("s1", 5.0)
	entry, ok := scheduler.Entry("s1")
	if !ok {
		t.Fatal("expected dispatch entry for s1")
	}
	if entry.Action != "exclude" {
		t.Fatalf("overflowing station should be excluded, got %q", entry.Action)
	}
}
