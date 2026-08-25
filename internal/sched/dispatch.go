package sched

import (

	"sewagepumpcontrol/internal/model"
)

func classifyLevel(level float64, thresholds model.Thresholds) model.LevelState {
	switch {
	case level >= thresholds.Overflow:
		return model.LevelOverflow
	case level >= thresholds.Start:
		return model.LevelHigh
	case level < thresholds.Stop:
		return model.LevelLow
	default:
		return model.LevelNormal
	}
}

func (s *Scheduler) Dispatch() []model.DispatchEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state = model.SchedPlanning
	_ = s.transitionLocked(model.SchedDispatching)
	for stationID, level := range s.cache {
		if s.overflow[stationID] || s.faults[stationID] {
			continue
		}
		action := s.decideLocked(stationID, level)
		s.version++
		s.table[stationID] = model.DispatchEntry{
			StationID: stationID,
			Action:    action,
			Level:     level,
			Version:   s.version,
			UpdatedAt: s.now().UTC(),
		}
	}
	_ = s.transitionLocked(model.SchedSettled)
	return s.tableSnapshotLocked()
}

func (s *Scheduler) transitionLocked(to model.SchedState) bool {
	if !model.CanSchedTransition(s.state, to) {
		return false
	}
	s.state = to
	return true
}

