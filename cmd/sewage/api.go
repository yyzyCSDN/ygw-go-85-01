package main

import (
	"encoding/json"
	"net/http"
)

type stationView struct {
	ID         string     `json:"id"`
	Level      float64    `json:"level"`
	State      string     `json:"state"`
	Overflow   bool       `json:"overflow"`
	Pumps      []pumpView `json:"pumps"`
}

type pumpView struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

type dispatchView struct {
	StationID string  `json:"station_id"`
	Action    string  `json:"action"`
	Level     float64 `json:"level"`
	Version   int     `json:"version"`
}

type alarmView struct {
	StationID string `json:"station_id"`
	Kind      string `json:"kind"`
	Raised    bool   `json:"raised"`
}

func writeJSON(w http.ResponseWriter, status int, value interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
