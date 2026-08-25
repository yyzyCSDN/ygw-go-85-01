package level

import (
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestLevelStateMachineKeepsDropping(t *testing.T) {
	monitor := NewMonitor(model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5})
	monitor.Report("s1", 5.0)
	if monitor.State("s1") != model.LevelOverflow {
		t.Fatalf("expected overflow, got %s", monitor.State("s1"))
	}
	monitor.Report("s1", 1.0)
	if monitor.State("s1") != model.LevelDropping {
		t.Fatalf("expected dropping intermediate state, got %s", monitor.State("s1"))
	}
}
