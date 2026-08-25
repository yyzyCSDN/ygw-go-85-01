package main

import (
	"net/http"
)

func (s *server) handleStationDetail(w http.ResponseWriter, r *http.Request) {
	stationID := r.PathValue("id")
	writeJSON(w, http.StatusOK, s.system.StationDetail(stationID))
}

func (s *server) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.system.ConfigView())
}
