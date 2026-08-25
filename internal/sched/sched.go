package sched

import (
	"sort"
	"sync"
	"time"

	"sewagepumpcontrol/internal/model"
)

type PumpSource func(stationID string) []*model.Pump

// Scheduler 维护调度表与各泵站的液位缓存。所有公开方法都通过 mu 串行化对
// table/cache/overflow/faults 等共享 map 的访问，避免并发上报触发
// "concurrent map writes" 或后写覆盖前写导致调度表丢失泵站。
type Scheduler struct {
	mu         sync.RWMutex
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
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

// ApplyLevel 登记一次液位上报并刷新该泵站的调度项。调度表以 stationID 为键，
// 直接覆写当前条目，因此每个泵站恰好登记一次，不会因并发上报互相覆盖丢失。
func (s *Scheduler) ApplyLevel(stationID string, level float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.refreshCacheLocked(stationID, level)
	s.planLocked(stationID, level)
}

func (s *Scheduler) refreshCacheLocked(stationID string, level float64) {
	s.cache[stationID] = level
}

func (s *Scheduler) invalidateCacheLocked(stationID string) {
	delete(s.cache, stationID)
}

// planLocked 在持写锁时被调用，直接以 stationID 为键写入调度表。旧的"重建
// snapshot 后整体替换 s.table"写法在并发下会让各协程各自读旧表、各自整体
// 重赋值，最后一次写入丢掉其余泵站；改为单键写入后调度表只会累积，不会丢站。
func (s *Scheduler) planLocked(stationID string, level float64) {
	action := s.decideLocked(stationID, level)
	s.version++
	entry := model.DispatchEntry{
		StationID: stationID,
		Action:    action,
		Level:     level,
		Version:   s.version,
		UpdatedAt: s.now().UTC(),
	}
	s.table[stationID] = entry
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
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cache[stationID]
}

// Table 返回调度表的完整快照，已排序。读快照走读锁，多个并发的查询协程
// 互不阻塞，且看到的是一致性副本。
func (s *Scheduler) Table() []model.DispatchEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()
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
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.table[stationID]
	return entry, ok
}

func (s *Scheduler) SetOverflow(stationID string, overflowing bool) {
	s.mu.Lock()
	previous := s.overflow[stationID]
	s.overflow[stationID] = overflowing
	s.mu.Unlock()
	if previous != overflowing {
		s.replanStation(stationID)
	}
}

// replanStation 在溢出状态翻转后重新规划该站，独立获取写锁，
// 不与 SetOverflow 的临界区嵌套。
func (s *Scheduler) replanStation(stationID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.replanStationLocked(stationID)
}

func (s *Scheduler) replanStationLocked(stationID string) {
	level, ok := s.cache[stationID]
	if !ok {
		return
	}
	s.planLocked(stationID, level)
}

func (s *Scheduler) SetFault(stationID string, faulty bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.persistFaultLocked(stationID, faulty)
}

func (s *Scheduler) Faulty(stationID string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.faults[stationID]
}

func (s *Scheduler) Recover() []string {
	s.mu.Lock()
	s.faults = s.snapshotFaultsLocked()
	faults := s.faults
	s.mu.Unlock()
	healthy := healthyStations(faults)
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
	s.mu.Lock()
	defer s.mu.Unlock()
	s.invalidateCacheLocked(stationID)
}

func (s *Scheduler) Stations() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	stations := make([]string, 0, len(s.cache))
	for stationID := range s.cache {
		stations = append(stations, stationID)
	}
	sort.Strings(stations)
	return stations
}
