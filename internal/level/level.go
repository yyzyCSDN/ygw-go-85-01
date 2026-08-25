package level

import (
	"sync"
	"time"

	"sewagepumpcontrol/internal/model"
)

type Telemetry struct {
	StationID string
	Level     float64
	At        time.Time
}

type Monitor struct {
	mu         sync.Mutex
	levels     map[string]float64
	states     map[string]model.LevelState
	telemetry  map[string]Telemetry
	history    map[string]*History
	thresholds model.Thresholds
	onUpdate   func(stationID string, level float64, state model.LevelState)
	now        func() time.Time
}

func NewMonitor(thresholds model.Thresholds) *Monitor {
	return &Monitor{
		levels:     make(map[string]float64),
		states:     make(map[string]model.LevelState),
		telemetry:  make(map[string]Telemetry),
		history:    make(map[string]*History),
		thresholds: thresholds,
		now:        time.Now,
	}
}

func (m *Monitor) applyTelemetryLocked(stationID string, level float64, state model.LevelState) {
	m.telemetry[stationID] = Telemetry{StationID: stationID, Level: level, At: m.now().UTC()}
}

func (m *Monitor) SetOnUpdate(fn func(stationID string, level float64, state model.LevelState)) {
	m.mu.Lock()
	m.onUpdate = fn
	m.mu.Unlock()
}

func (m *Monitor) Classify(level float64) model.LevelState {
	switch {
	case level >= m.thresholds.Overflow:
		return model.LevelOverflow
	case level >= m.thresholds.Start:
		return model.LevelHigh
	case level < m.thresholds.Stop:
		return model.LevelLow
	default:
		return model.LevelNormal
	}
}

func (m *Monitor) Report(stationID string, level float64) model.LevelState {
	m.mu.Lock()
	m.levels[stationID] = level
	state := m.transitionLocked(m.states[stationID], level)
	m.states[stationID] = state
	m.applyTelemetryLocked(stationID, level, state)
	history := m.history[stationID]
	if history == nil {
		history = NewHistory(128)
		m.history[stationID] = history
	}
	history.Add(level, m.now().UnixNano())
	fn := m.onUpdate
	m.mu.Unlock()
	if fn != nil {
		fn(stationID, level, state)
	}
	return state
}

func (m *Monitor) transitionLocked(previous model.LevelState, level float64) model.LevelState {
	current := m.Classify(level)
	return model.ClassifyTransition(previous, current)
}

func (m *Monitor) Level(stationID string) (float64, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.levels[stationID]
	return value, ok
}

func (m *Monitor) Latest(stationID string) (Telemetry, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	value, ok := m.telemetry[stationID]
	return value, ok
}

func (m *Monitor) Stations() []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	stations := make([]string, 0, len(m.levels))
	for stationID := range m.levels {
		stations = append(stations, stationID)
	}
	return stations
}

func (m *Monitor) History(stationID string) *History {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.history[stationID]
}

func (m *Monitor) State(stationID string) model.LevelState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.states[stationID]
}
