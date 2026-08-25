package sched

import "sewagepumpcontrol/internal/model"

func (s *Scheduler) HistorySize() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.history)
}

func (s *Scheduler) LatestEntry(stationID string) (model.DispatchEntry, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for index := len(s.history) - 1; index >= 0; index-- {
		if s.history[index].StationID == stationID {
			return s.history[index], true
		}
	}
	return model.DispatchEntry{}, false
}



