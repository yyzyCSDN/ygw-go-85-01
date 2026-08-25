package level

import (
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestClassifyZones(t *testing.T) {
	thresholds := model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}
	monitor := NewMonitor(thresholds)
	cases := []struct {
		level float64
		state model.LevelState
	}{
		{5.0, model.LevelOverflow},
		{4.0, model.LevelHigh},
		{2.5, model.LevelNormal},
		{1.0, model.LevelLow},
	}
	for _, entry := range cases {
		got := monitor.Classify(entry.level)
		if got != entry.state {
			t.Fatalf("classify(%v) = %s, want %s", entry.level, got, entry.state)
		}
	}
}

func TestZoneFor(t *testing.T) {
	thresholds := model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}
	if ZoneFor(5.0, thresholds) != ZoneDanger {
		t.Fatal("high level should be danger zone")
	}
	if ZoneFor(4.0, thresholds) != ZoneWatch {
		t.Fatal("mid level should be watch zone")
	}
	if ZoneFor(1.0, thresholds) != ZoneSafe {
		t.Fatal("low level should be safe zone")
	}
}
