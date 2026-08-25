package model

import "testing"

func TestPumpStateTransitions(t *testing.T) {
	cases := []struct {
		from   PumpState
		to     PumpState
		allowed bool
	}{
		{PumpIdle, PumpStarting, true},
		{PumpStarting, PumpRunning, true},
		{PumpStarting, PumpStopped, true},
		{PumpRunning, PumpStopped, true},
		{PumpStopped, PumpIdle, true},
		{PumpStopped, PumpStarting, true},
		{PumpRunning, PumpStarting, false},
		{PumpIdle, PumpRunning, false},
	}
	for _, entry := range cases {
		got := CanPumpTransition(entry.from, entry.to)
		if got != entry.allowed {
			t.Fatalf("transition %s -> %s = %t, want %t", entry.from, entry.to, got, entry.allowed)
		}
	}
}

func TestLevelStateTransitions(t *testing.T) {
	if !CanLevelTransition(LevelNormal, LevelOverflow) {
		t.Fatal("normal should transition to overflow")
	}
	if !CanLevelTransition(LevelOverflow, LevelDropping) {
		t.Fatal("overflow should transition to dropping")
	}
	if CanLevelTransition(LevelOverflow, LevelHigh) {
		t.Fatal("overflow should not transition directly to high")
	}
}

func TestStateValidity(t *testing.T) {
	if !PumpRunning.Valid() || !LevelNormal.Valid() || !SchedSettled.Valid() {
		t.Fatal("valid states should be recognized")
	}
	if PumpState(99).Valid() {
		t.Fatal("out-of-range pump state should be invalid")
	}
}
