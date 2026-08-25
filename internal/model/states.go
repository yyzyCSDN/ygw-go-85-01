package model

var levelTransitions = map[LevelState]map[LevelState]bool{
	LevelLow: {
		LevelNormal: true,
		LevelHigh:   true,
	},
	LevelNormal: {
		LevelLow:     true,
		LevelHigh:    true,
		LevelOverflow: true,
	},
	LevelHigh: {
		LevelNormal:   true,
		LevelOverflow: true,
	},
	LevelOverflow: {
		LevelDropping: true,
	},
	LevelDropping: {
		LevelNormal: true,
		LevelLow:    true,
	},
}

func CanLevelTransition(from, to LevelState) bool {
	if from == to {
		return true
	}
	return levelTransitions[from][to]
}

var pumpTransitions = map[PumpState]map[PumpState]bool{
	PumpIdle: {
		PumpStarting: true,
	},
	PumpStarting: {
		PumpRunning: true,
		PumpStopped: true,
	},
	PumpRunning: {
		PumpStopped: true,
	},
	PumpStopped: {
		PumpIdle:    true,
		PumpStarting: true,
	},
}

func CanPumpTransition(from, to PumpState) bool {
	if from == to {
		return true
	}
	return pumpTransitions[from][to]
}

var schedTransitions = map[SchedState]map[SchedState]bool{
	SchedPlanning: {
		SchedDispatching: true,
	},
	SchedDispatching: {
		SchedSettled: true,
	},
	SchedSettled: {
		SchedPlanning: true,
	},
}

func CanSchedTransition(from, to SchedState) bool {
	if from == to {
		return true
	}
	return schedTransitions[from][to]
}

func (s LevelState) Valid() bool {
	return s >= LevelLow && s <= LevelDropping
}

func (s PumpState) Valid() bool {
	return s >= PumpIdle && s <= PumpStopped
}

func (s SchedState) Valid() bool {
	return s >= SchedPlanning && s <= SchedSettled
}






