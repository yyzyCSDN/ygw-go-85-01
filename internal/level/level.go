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

// Monitor 维护各泵站的液位、状态与历史。levels/states/telemetry/history 是
// 共享 map，Report 与各类查询都通过 mu 串行化访问，避免并发上报触发
// "concurrent map writes"。
type Monitor struct {
	mu         sync.RWMutex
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
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.classifyLocked(level)
}

func (m *Monitor) classifyLocked(level float64) model.LevelState {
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

// Report 登记一次液位上报。在写锁内更新完所有共享 map、构造好回调所需的值
// 后，先释放写锁再回调 onUpdate——这样调度器/溢出/告警在回调里既不会持有
// monitor 的锁（避免回调链路再入 monitor 时自死锁），也缩短了临界区。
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
	current := m.classifyLocked(level)
	return model.ClassifyTransition(previous, current)
}

func (m *Monitor) Level(stationID string) (float64, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.levels[stationID]
	return value, ok
}

func (m *Monitor) Latest(stationID string) (Telemetry, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	value, ok := m.telemetry[stationID]
	return value, ok
}

func (m *Monitor) Stations() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	stations := make([]string, 0, len(m.levels))
	for stationID := range m.levels {
		stations = append(stations, stationID)
	}
	return stations
}

func (m *Monitor) History(stationID string) *History {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.history[stationID]
}

func (m *Monitor) State(stationID string) model.LevelState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.states[stationID]
}
