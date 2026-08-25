package sched

import (
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestRecoveryUsesLatestSnapshot(t *testing.T) {
	scheduler := NewScheduler(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}, nil)
	scheduler.SetFault("s1", true)
	scheduler.SetFault("s1", false)
	scheduler.Recover()
	if scheduler.Faulty("s1") {
		t.Fatal("recovered station should not be re-marked faulty")
	}
}
