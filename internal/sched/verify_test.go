package sched

import (
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestLevelCacheInvalidatedOnTelemetry(t *testing.T) {
	scheduler := NewScheduler(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}, nil)
	scheduler.ApplyLevel("s1", 2.0)
	scheduler.ApplyLevel("s1", 4.5)
	if scheduler.LevelAt("s1") != 4.5 {
		t.Fatalf("scheduler should use latest level, got %v", scheduler.LevelAt("s1"))
	}
}
