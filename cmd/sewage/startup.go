package main

import (
	"path/filepath"
	"sort"
	"time"

	"sewagepumpcontrol/internal/alarm"
	"sewagepumpcontrol/internal/level"
	"sewagepumpcontrol/internal/model"
	"sewagepumpcontrol/internal/overflow"
	"sewagepumpcontrol/internal/pump"
	"sewagepumpcontrol/internal/record"
	"sewagepumpcontrol/internal/rotate"
	"sewagepumpcontrol/internal/sched"
)

type System struct {
	config    Config
	monitor   *level.Monitor
	scheduler *sched.Scheduler
	pumps     map[string]*pump.Controller
	groups    map[string]*pump.Group
	maintenance *pump.Maintenance
	rotators  map[string]*rotate.Rotator
	overflow  *overflow.Detector
	alarms    *alarm.Manager
	recorder  *record.Recorder
	journal   *record.Journal
	stationIDs []string
}

func buildSystem(cfg Config) *System {
	thresholds := model.Thresholds{
		Start:    cfg.StartLevel,
		Stop:     cfg.StopLevel,
		Overflow: cfg.OverflowLevel,
	}
	monitor := level.NewMonitor(thresholds)
	pumps := make(map[string]*pump.Controller)
	groups := make(map[string]*pump.Group)
	rotators := make(map[string]*rotate.Rotator)
	stationIDs := []string{"station-a", "station-b", "station-c"}
	for _, stationID := range stationIDs {
		controller := pump.NewController(stationID, []string{"p1", "p2"})
		pumps[stationID] = controller
		groups[stationID] = pump.NewGroup(stationID, controller)
		rotators[stationID] = rotate.NewRotator(stationID, controller)
	}
	scheduler := sched.NewScheduler(thresholds, func(stationID string) []*model.Pump {
		controller, ok := pumps[stationID]
		if !ok {
			return nil
		}
		return controller.PumpPointers()
	})
	overflowDetector := overflow.NewDetector(cfg.OverflowLevel, scheduler)
	alarms := alarm.NewManager(func(stationID string, recovered bool) error {
		scheduler.SetFault(stationID, !recovered)
		return nil
	})
	for _, stationID := range stationIDs {
		controller := pumps[stationID]
		controller.SetStartFailureHandler(func(sid, pid string, err error) {
			alarms.Raise(sid, "pump-failure")
			scheduler.SetFault(sid, true)
		})
	}
	recorder := record.NewRecorder(filepath.Join(cfg.DataDir, "run.log"), cfg.RecordLimit)
	journal := record.NewJournal(1024)
	maintenance := pump.NewMaintenance(24 * time.Hour)
	monitor.SetOnUpdate(func(stationID string, level float64, state model.LevelState) {
		// 检测溢流须先于调度规划:溢流标志被写入后,调度才能把该泵站排除,
		// 避免溢流当拍仍被规划为启停,从而与溢流处理并发冲突。
		if overflowDetector.Check(stationID, level) {
			alarms.Raise(stationID, "overflow")
		}
		scheduler.ApplyLevel(stationID, level)
	})
	system := &System{
		config:     cfg,
		monitor:    monitor,
		scheduler:  scheduler,
		pumps:      pumps,
		groups:     groups,
		maintenance: maintenance,
		rotators:   rotators,
		overflow:   overflowDetector,
		alarms:     alarms,
		recorder:   recorder,
		journal:    journal,
		stationIDs: stationIDs,
	}
	sort.Strings(system.stationIDs)
	return system
}

func (s *System) ReportLevel(stationID string, levelValue float64) model.LevelState {
	state := s.monitor.Report(stationID, levelValue)
	event := model.RecordEvent{
		StationID: stationID,
		Kind:      "level",
		Message:   state.String(),
	}
	_ = s.recorder.Write(event)
	s.journal.Append(event)
	return state
}

func (s *System) StartPump(stationID, pumpID string) error {
	controller, ok := s.pumps[stationID]
	if !ok {
		return model.ErrStationNotFound
	}
	return controller.Start(pumpID)
}

func (s *System) StopPump(stationID, pumpID string) error {
	controller, ok := s.pumps[stationID]
	if !ok {
		return model.ErrStationNotFound
	}
	return controller.Stop(pumpID)
}

func (s *System) MarkOverflow(stationID string) bool {
	value, _ := s.monitor.Level(stationID)
	return s.overflow.Check(stationID, value)
}

func (s *System) Recover(stationID string) error {
	return s.alarms.Recover(stationID)
}

func (s *System) StationViews() []stationView {
	views := make([]stationView, 0, len(s.stationIDs))
	for _, stationID := range s.stationIDs {
		levelValue, _ := s.monitor.Level(stationID)
		views = append(views, stationView{
			ID:       stationID,
			Level:    levelValue,
			State:    s.monitor.Classify(levelValue).String(),
			Overflow: s.overflow.IsOverflowing(stationID),
			Pumps:    s.pumpViews(stationID),
		})
	}
	return views
}

func (s *System) pumpViews(stationID string) []pumpView {
	controller, ok := s.pumps[stationID]
	if !ok {
		return nil
	}
	out := make([]pumpView, 0)
	for _, item := range controller.Pumps() {
		out = append(out, pumpView{ID: item.ID, State: item.State.String()})
	}
	return out
}

func (s *System) DispatchViews() []dispatchView {
	entries := s.scheduler.Table()
	out := make([]dispatchView, 0, len(entries))
	for _, entry := range entries {
		out = append(out, dispatchView{
			StationID: entry.StationID,
			Action:    entry.Action,
			Level:     entry.Level,
			Version:   entry.Version,
		})
	}
	return out
}

func (s *System) AlarmViews() []alarmView {
	raised := s.alarms.Raised()
	out := make([]alarmView, 0, len(raised))
	for _, entry := range raised {
		out = append(out, alarmView{StationID: entry.StationID, Kind: entry.Kind, Raised: entry.Raised})
	}
	return out
}

func (s *System) Overview() map[string]int {
	return s.scheduler.Overview()
}

func (s *System) JournalCount() int {
	return s.journal.Count()
}

func (s *System) SeverityCounts() map[string]int {
	return s.alarms.CountBySeverity()
}

func (s *System) StationDetail(stationID string) map[string]interface{} {
	levelValue, _ := s.monitor.Level(stationID)
	history := s.monitor.History(stationID)
	trend := 0.0
	movingAverage := 0.0
	percentile := 0.0
	if history != nil {
		trend = history.Trend()
		movingAverage = history.MovingAverage(8)
		percentile = history.Percentile(0.9)
	}
	nextLevel, willOverflow := s.overflow.Predict(stationID, levelValue)
	requiredPumps := 0
	headroom := 0.0
	if group, ok := s.groups[stationID]; ok {
		requiredPumps = group.RequiredPumps(levelValue, s.config.StartLevel)
		headroom = group.Headroom(levelValue, s.config.OverflowLevel)
	}
	mostWorn := ""
	if rotator, ok := s.rotators[stationID]; ok {
		mostWorn = rotator.MostWorn()
	}
	return map[string]interface{}{
		"station_id":       stationID,
		"level":            levelValue,
		"state":            s.monitor.State(stationID).String(),
		"trend":            trend,
		"moving_average":   movingAverage,
		"percentile_90":    percentile,
		"predicted_level":  nextLevel,
		"will_overflow":    willOverflow,
		"required_pumps":   requiredPumps,
		"headroom":         headroom,
		"most_worn":        mostWorn,
		"severity":         s.alarms.Severity(stationID).String(),
		"pump_state":       s.safePumpState(stationID),
		"strategy":         s.scheduler.Strategy().String(),
		"zone":             s.monitor.Zone(stationID).String(),
	}
}

func (s *System) Snapshot() model.Snapshot {
	snapshot := model.NewSnapshot()
	for _, stationID := range s.stationIDs {
		levelValue, _ := s.monitor.Level(stationID)
		controller, ok := s.pumps[stationID]
		if !ok {
			continue
		}
		station := model.PumpStation{
			ID:         stationID,
			Level:      levelValue,
			LevelState: s.monitor.State(stationID),
			Overflow:   s.overflow.IsOverflowing(stationID),
			Pumps:      controller.Pumps(),
		}
		snapshot.Stations[stationID] = station
	}
	return snapshot
}

func (s *System) OverdueMaintenance() []string {
	out := make([]string, 0)
	for _, stationID := range s.stationIDs {
		controller, ok := s.pumps[stationID]
		if !ok {
			continue
		}
		ids := make([]string, 0)
		for _, item := range controller.Pumps() {
			ids = append(ids, item.ID)
		}
		out = append(out, s.maintenance.Overdue(ids)...)
	}
	return out
}

func (s *System) safePumpState(stationID string) string {
	controller, ok := s.pumps[stationID]
	if !ok {
		return ""
	}
	return controller.SafeState("p1").String()
}

func (s *System) HistorySize() int {
	return s.scheduler.HistorySize()
}

func (s *System) Rotate(stationID string) (string, error) {
	rotator, ok := s.rotators[stationID]
	if !ok {
		return "", model.ErrStationNotFound
	}
	return rotator.Rotate()
}

func (s *System) LevelHistory(stationID string, limit int) []level.HistoryPoint {
	history := s.monitor.History(stationID)
	if history == nil {
		return nil
	}
	return history.Recent(limit)
}

func (s *System) LatestEntry(stationID string) (model.DispatchEntry, bool) {
	return s.scheduler.LatestEntry(stationID)
}

func (s *System) ConfigView() map[string]interface{} {
	policy := record.DefaultRotationPolicy().Normalize()
	return map[string]interface{}{
		"start_level":    s.config.StartLevel,
		"stop_level":     s.config.StopLevel,
		"overflow_level": s.config.OverflowLevel,
		"record_limit":   s.config.RecordLimit,
		"archive_name":   policy.ArchiveName("run.log", s.recorderClock()),
	}
}

func (s *System) recorderClock() time.Time {
	return time.Now().UTC()
}
