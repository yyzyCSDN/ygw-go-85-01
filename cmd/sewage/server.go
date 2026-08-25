package main

import (
	"net/http"
)

type server struct {
	system *System
	mux    *http.ServeMux
}

func newServer(system *System) *server {
	s := &server{system: system, mux: http.NewServeMux()}
	s.routes()
	return s
}

func (s *server) routes() {
	s.mux.HandleFunc("GET /healthz", s.handleHealth)
	s.mux.HandleFunc("GET /api/v1/stations", s.handleListStations)
	s.mux.HandleFunc("GET /api/v1/stations/{id}", s.handleStationDetail)
	s.mux.HandleFunc("GET /api/v1/stations/{id}/history", s.handleLevelHistory)
	s.mux.HandleFunc("POST /api/v1/stations/{id}/rotate", s.handleRotate)
	s.mux.HandleFunc("GET /api/v1/dispatch", s.handleDispatch)
	s.mux.HandleFunc("GET /api/v1/alarms", s.handleAlarms)
	s.mux.HandleFunc("GET /api/v1/stats", s.handleStats)
	s.mux.HandleFunc("GET /api/v1/config", s.handleConfig)
	s.mux.HandleFunc("POST /api/v1/stations/{id}/level", s.handleReportLevel)
	s.mux.HandleFunc("POST /api/v1/stations/{id}/pumps/{pid}/start", s.handleStartPump)
	s.mux.HandleFunc("POST /api/v1/stations/{id}/pumps/{pid}/stop", s.handleStopPump)
	s.mux.HandleFunc("POST /api/v1/stations/{id}/overflow", s.handleOverflow)
	s.mux.HandleFunc("POST /api/v1/stations/{id}/recover", s.handleRecover)
	s.mux.Handle("/", http.FileServer(http.Dir("./web")))
}

func (s *server) Serve(addr string) error {
	return http.ListenAndServe(addr, s.mux)
}
