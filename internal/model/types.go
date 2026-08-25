package model

import (
	"fmt"
	"time"
)

type LevelState int

const (
	LevelLow LevelState = iota
	LevelNormal
	LevelHigh
	LevelOverflow
	LevelDropping
)

func (s LevelState) String() string {
	switch s {
	case LevelLow:
		return "low"
	case LevelNormal:
		return "normal"
	case LevelHigh:
		return "high"
	case LevelOverflow:
		return "overflow"
	case LevelDropping:
		return "dropping"
	default:
		return "unknown"
	}
}

func (s LevelState) Elevated() bool {
	return s == LevelHigh || s == LevelOverflow
}

type PumpState int

const (
	PumpIdle PumpState = iota
	PumpStarting
	PumpRunning
	PumpStopped
)

func (s PumpState) String() string {
	switch s {
	case PumpIdle:
		return "idle"
	case PumpStarting:
		return "starting"
	case PumpRunning:
		return "running"
	case PumpStopped:
		return "stopped"
	default:
		return "unknown"
	}
}

func (s PumpState) Active() bool {
	return s == PumpRunning || s == PumpStarting
}

type SchedState int

const (
	SchedPlanning SchedState = iota
	SchedDispatching
	SchedSettled
)

func (s SchedState) String() string {
	switch s {
	case SchedPlanning:
		return "planning"
	case SchedDispatching:
		return "dispatching"
	case SchedSettled:
		return "settled"
	default:
		return "unknown"
	}
}

func (s SchedState) Settled() bool {
	return s == SchedSettled
}

type Thresholds struct {
	Start    float64
	Stop     float64
	Overflow float64
}

type Pump struct {
	ID        string
	StationID string
	State     PumpState
	StartedAt time.Time
	Runtime   time.Duration
}

type PumpStation struct {
	ID         string
	Level      float64
	LevelState LevelState
	Overflow   bool
	Pumps      []Pump
}

type DispatchEntry struct {
	StationID string
	Action    string
	Level     float64
	Version   int
	UpdatedAt time.Time
}

type Alarm struct {
	StationID string
	Kind      string
	Raised    bool
	RaisedAt  time.Time
	ClearedAt time.Time
}

type RecordEvent struct {
	StationID string
	Kind      string
	Message   string
	At        time.Time
}

func (e RecordEvent) Line() string {
	return fmt.Sprintf("%s\t%s\t%s\t%s", e.At.UTC().Format(time.RFC3339Nano), e.StationID, e.Kind, e.Message)
}
