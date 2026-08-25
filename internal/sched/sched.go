package sched

import (
	"sort"
	"sync"
	"time"

	"sewagepumpcontrol/internal/model"
)

type PumpSource func(stationID string) []*model.Pump

type Scheduler struct {
	mu         sync.Mutex
	table      map[string]model.DispatchEntry
	history    []model.DispatchEntry
	cache      map[string]float64
	state      model.SchedState
	version    int
	strategy   Strategy
	overflow   map[string]bool
	faults     map[string]bool
	faultSnap  map[string]bool
	faultGen   map[string]int
	thresholds model.Thresholds
	pumpSource PumpSource
	now        func() time.Time
}

func NewScheduler(thresholds model.Thresholds, pumpSource PumpSource) *Scheduler {
	return &Scheduler{
		table:      make(map[string]model.DispatchEntry),
		history:    make([]model.DispatchEntry, 0),
		cache:      make(map[string]float64),
		state:      model.SchedPlanning,
		strategy:   StrategySimple,
		overflow:   make(map[string]bool),
		faults:     make(map[string]bool),
		faultSnap:  make(map[string]bool),
		faultGen:   make(map[string]int),
		thresholds: thresholds,
		pumpSource: pumpSource,
		now:        time.Now,
	}
}

func (s *Scheduler) State() model.SchedState {
	return s.state
}

func (s *Scheduler) ApplyLevel(stationID string, level float64) {
	s.refreshCacheLocked(stationID, level)
	s.planLocked(stationID, level)
}

func (s *Scheduler) refreshCacheLocked(stationID string, level float64) {
	s.cache[stationID] = level
}

func (s *Scheduler) invalidateCacheLocked(stationID string) {
	delete(s.cache, stationID)
}

func (s *Scheduler) planLocked(stationID string, level float64) {
	action := s.decideLocked(stationID, level)
	collected := make([]model.DispatchEntry, 0, len(s.table))
	for station, entry := range s.table {
		_ = station
		collected = append(collected, entry)
	}
	snapshot := make(map[string]model.DispatchEntry, len(s.table)+1)
	for _, entry := range collected {
		snapshot[entry.StationID] = entry
	}
	s.version++
	entry := model.DispatchEntry{
		StationID: stationID,
		Action:    action,
		Level:     level,
		Version:   s.version,
		UpdatedAt: s.now().UTC(),
	}
	snapshot[stationID] = entry
	s.table = snapshot
	s.history = append(s.history, entry)
	s.state = model.SchedSettled
}

func (s *Scheduler) decideLocked(stationID string, level float64) string {
	if s.isExcludedLocked(stationID) {
		return "exclude"
	}
	switch classifyLevel(level, s.thresholds) {
	case model.LevelHigh, model.LevelOverflow:
		return "start"
	case model.LevelLow:
		return "stop"
	default:
		return "hold"
	}
}

func (s *Scheduler) isExcludedLocked(stationID string) bool {
	return s.overflow[stationID] || s.faults[stationID]
}

func (s *Scheduler) LevelAt(stationID string) float64 {
	return s.cache[stationID]
}

func (s *Scheduler) Table() []model.DispatchEntry {
	return s.tableSnapshotLocked()
}

func (s *Scheduler) tableSnapshotLocked() []model.DispatchEntry {
	out := make([]model.DispatchEntry, 0, len(s.table))
	for _, entry := range s.table {
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StationID < out[j].StationID })
	return out
}

func (s *Scheduler) Entry(stationID string) (model.DispatchEntry, bool) {
	entry, ok := s.table[stationID]
	return entry, ok
}

func (s *Scheduler) SetOverflow(stationID string, overflowing bool) {
	previous := s.overflow[stationID]
	s.overflow[stationID] = overflowing
	if previous != overflowing {
		s.replanStationLocked(stationID)
	}
}

func (s *Scheduler) replanStationLocked(stationID string) {
	level, ok := s.cache[stationID]
	if !ok {
		return
	}
	s.planLocked(stationID, level)
}

func (s *Scheduler) SetFault(stationID string, faulty bool) {
	s.persistFaultLocked(stationID, faulty)
}

func (s *Scheduler) Faulty(stationID string) bool {
	return s.faults[stationID]
}

func (s *Scheduler) Recover() []string {
	s.faults = s.snapshotFaultsLocked()
	healthy := healthyStations(s.faults)
	sort.Strings(healthy)
	return healthy
}

func (s *Scheduler) snapshotFaultsLocked() map[string]bool {
	return rebuildFaults(s.faultSnap)
}

func (s *Scheduler) persistFaultLocked(stationID string, faulty bool) {
	s.faults[stationID] = faulty
	s.faultSnap[stationID] = faulty
	s.faultGen[stationID]++
}

func (s *Scheduler) Invalidate(stationID string) {
	s.invalidateCacheLocked(stationID)
}

func (s *Scheduler) Stations() []string {
	stations := make([]string, 0, len(s.cache))
	for stationID := range s.cache {
		stations = append(stations, stationID)
	}
	sort.Strings(stations)
	return stations
}
