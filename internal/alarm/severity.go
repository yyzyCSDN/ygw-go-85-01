package alarm

type Severity int

const (
	SeverityInfo Severity = iota
	SeverityWarning
	SeverityCritical
)

func (s Severity) String() string {
	switch s {
	case SeverityCritical:
		return "critical"
	case SeverityWarning:
		return "warning"
	default:
		return "info"
	}
}

func SeverityFor(kind string) Severity {
	switch kind {
	case "overflow":
		return SeverityCritical
	case "pump-failure":
		return SeverityWarning
	default:
		return SeverityInfo
	}
}

func (m *Manager) Severity(stationID string) Severity {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.alarms[stationID]
	if !ok || !entry.Raised {
		return SeverityInfo
	}
	return SeverityFor(entry.Kind)
}

func (m *Manager) CountBySeverity() map[string]int {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := map[string]int{"info": 0, "warning": 0, "critical": 0}
	for _, entry := range m.alarms {
		if !entry.Raised {
			continue
		}
		out[SeverityFor(entry.Kind).String()]++
	}
	return out
}

