package sched

import (
	"testing"

	"sewagepumpcontrol/internal/model"
)

func TestClassifyLevel(t *testing.T) {
	thresholds := model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}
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
		got := classifyLevel(entry.level, thresholds)
		if got != entry.state {
			t.Fatalf("classifyLevel(%v) = %s, want %s", entry.level, got, entry.state)
		}
	}
}

func TestStrategyNames(t *testing.T) {
	if StrategySimple.String() != "simple" {
		t.Fatal("simple strategy name mismatch")
	}
	if StrategyHysteresis.String() != "hysteresis" {
		t.Fatal("hysteresis strategy name mismatch")
	}
}
