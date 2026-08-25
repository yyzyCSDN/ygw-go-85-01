package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"sewagepumpcontrol/internal/model"
)

func (s *server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) handleListStations(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{"stations": s.system.StationViews()})
}

func (s *server) handleDispatch(w http.ResponseWriter, r *http.Request) {
	entries := s.system.DispatchViews()
	writeJSON(w, http.StatusOK, map[string]interface{}{"entries": entries})
}

func (s *server) handleAlarms(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]interface{}{"alarms": s.system.AlarmViews()})
}

func (s *server) handleReportLevel(w http.ResponseWriter, r *http.Request) {
	stationID := r.PathValue("id")
	var body struct {
		Level float64 `json:"level"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	state := s.system.ReportLevel(stationID, body.Level)
	writeJSON(w, http.StatusOK, map[string]string{"station_id": stationID, "state": state.String()})
}

func (s *server) handleStartPump(w http.ResponseWriter, r *http.Request) {
	stationID := r.PathValue("id")
	pumpID := r.PathValue("pid")
	if err := s.system.StartPump(stationID, pumpID); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"station_id": stationID, "pump_id": pumpID, "state": model.PumpRunning.String()})
}

func (s *server) handleStopPump(w http.ResponseWriter, r *http.Request) {
	stationID := r.PathValue("id")
	pumpID := r.PathValue("pid")
	if err := s.system.StopPump(stationID, pumpID); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"station_id": stationID, "pump_id": pumpID, "state": model.PumpStopped.String()})
}

func (s *server) handleOverflow(w http.ResponseWriter, r *http.Request) {
	stationID := r.PathValue("id")
	overflowing := s.system.MarkOverflow(stationID)
	writeJSON(w, http.StatusOK, map[string]interface{}{"station_id": stationID, "overflow": overflowing})
}

func (s *server) handleRecover(w http.ResponseWriter, r *http.Request) {
	stationID := r.PathValue("id")
	if err := s.system.Recover(stationID); err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"station_id": stationID, "recovered": strconv.FormatBool(true)})
}
