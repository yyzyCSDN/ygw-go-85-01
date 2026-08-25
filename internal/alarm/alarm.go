package alarm

import (
	"sort"
	"sync"
	"time"

	"sewagepumpcontrol/internal/model"
)

type Writeback func(stationID string, recovered bool) error

type Manager struct {
	mu        sync.Mutex
	alarms    map[string]model.Alarm
	writeback Writeback
	now       func() time.Time
}

func NewManager(writeback Writeback) *Manager {
	return &Manager{
		alarms:    make(map[string]model.Alarm),
		writeback: writeback,
		now:       time.Now,
	}
}

func (m *Manager) Raise(stationID, kind string) model.Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry := model.Alarm{StationID: stationID, Kind: kind, Raised: true, RaisedAt: m.now().UTC()}
	m.alarms[stationID] = entry
	return entry
}

func (m *Manager) Recover(stationID string) error {
	m.mu.Lock()
	if !m.isRaisedLocked(stationID) {
		m.mu.Unlock()
		return nil
	}
	writeback := m.writeback
	m.mu.Unlock()

	if writeback != nil {
		if err := writeback(stationID, true); err != nil {
			return err
		}
	}

	m.mu.Lock()
	m.recoverLocked(stationID)
	m.mu.Unlock()
	return nil
}

func (m *Manager) recoverLocked(stationID string) {
	if entry, ok := m.alarms[stationID]; ok {
		entry.Raised = false
		entry.ClearedAt = m.now().UTC()
		m.alarms[stationID] = entry
	}
}

func (m *Manager) isRaisedLocked(stationID string) bool {
	entry, ok := m.alarms[stationID]
	return ok && entry.Raised
}

func (m *Manager) Get(stationID string) (model.Alarm, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	entry, ok := m.alarms[stationID]
	return entry, ok
}

func (m *Manager) Raised() []model.Alarm {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]model.Alarm, 0)
	for _, entry := range m.alarms {
		if entry.Raised {
			out = append(out, entry)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].StationID < out[j].StationID })
	return out
}
