package level

import "sewagepumpcontrol/internal/model"

type Zone int

const (
	ZoneSafe Zone = iota
	ZoneWatch
	ZoneDanger
)

func (z Zone) String() string {
	switch z {
	case ZoneDanger:
		return "danger"
	case ZoneWatch:
		return "watch"
	default:
		return "safe"
	}
}

func ZoneFor(level float64, thresholds model.Thresholds) Zone {
	switch {
	case level >= thresholds.Overflow:
		return ZoneDanger
	case level >= thresholds.Start:
		return ZoneWatch
	default:
		return ZoneSafe
	}
}

func (m *Monitor) Zone(stationID string) Zone {
	m.mu.Lock()
	defer m.mu.Unlock()
	level, ok := m.levels[stationID]
	if !ok {
		return ZoneSafe
	}
	return ZoneFor(level, m.thresholds)
}
