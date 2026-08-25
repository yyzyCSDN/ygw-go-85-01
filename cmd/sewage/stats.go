package main

import (
	"net/http"
)

func (s *server) handleStats(w http.ResponseWriter, r *http.Request) {
	snapshot := s.system.Snapshot()
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"dispatch":   s.system.Overview(),
		"journal":    s.system.JournalCount(),
		"severity":   s.system.SeverityCounts(),
		"stations":   len(s.system.StationViews()),
		"history":    s.system.HistorySize(),
		"maintenance": s.system.OverdueMaintenance(),
		"snapshot":    snapshot.Summary(),
		"healthy":     snapshot.HealthyCount(),
		"elevated":    snapshot.ElevatedCount(),
		"recorder":    s.system.recorder.Summary(),
	})
}
