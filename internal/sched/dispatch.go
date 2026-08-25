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
		// 溢流/故障泵站交由 decideLocked 统一判为 exclude,而非跳过,
		// 否则表里会残留上次的 start/stop 旧条目,下游仍会据旧条目启停,
		// 与溢流处理并发冲突。所有站点走同一决策点,保证一致性。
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

