package pump

import (
	"sort"
	"sync"
	"time"
)

type Maintenance struct {
	mu        sync.Mutex
	last      map[string]time.Time
	interval  time.Duration
	now       func() time.Time
}

func NewMaintenance(interval time.Duration) *Maintenance {
	return &Maintenance{
		last:     make(map[string]time.Time),
		interval: interval,
		now:      time.Now,
	}
}

func (m *Maintenance) Mark(pumpID string) {
	m.mu.Lock()
	m.last[pumpID] = m.now().UTC()
	m.mu.Unlock()
}

func (m *Maintenance) Overdue(ids []string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]string, 0)
	for _, id := range ids {
		last, ok := m.last[id]
		if !ok || m.now().UTC().Sub(last) >= m.interval {
			out = append(out, id)
		}
	}
	sort.Strings(out)
	return out
}

