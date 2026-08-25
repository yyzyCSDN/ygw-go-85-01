package main

import (
	"net/http"
	"strconv"
)

func (s *server) handleRotate(w http.ResponseWriter, r *http.Request) {
	stationID := r.PathValue("id")
	next, err := s.system.Rotate(stationID)
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"station_id": stationID, "primary": next})
}

func (s *server) handleLevelHistory(w http.ResponseWriter, r *http.Request) {
	stationID := r.PathValue("id")
	limit := 64
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			limit = parsed
		}
	}
	points := s.system.LevelHistory(stationID, limit)
	writeJSON(w, http.StatusOK, map[string]interface{}{"station_id": stationID, "points": points})
}
