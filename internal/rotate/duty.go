package rotate

import (
	"sort"
	"sync"

	"sewagepumpcontrol/internal/model"
	"sewagepumpcontrol/internal/pump"
)

type DutyLog struct {
	mu      sync.Mutex
	entries map[string]int
}

func NewDutyLog() *DutyLog {
	return &DutyLog{entries: make(map[string]int)}
}

func (d *DutyLog) Record(pumpID string) {
	d.mu.Lock()
	d.entries[pumpID]++
	d.mu.Unlock()
}

func (d *DutyLog) Count(pumpID string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.entries[pumpID]
}

func (d *DutyLog) LeastUsed(ids []string) string {
	d.mu.Lock()
	defer d.mu.Unlock()
	if len(ids) == 0 {
		return ""
	}
	best := ids[0]
	bestCount := d.entries[best]
	for _, id := range ids[1:] {
		count := d.entries[id]
		if count < bestCount {
			best = id
			bestCount = count
		}
	}
	return best
}

func (d *DutyLog) Sorted(ids []string) []string {
	d.mu.Lock()
	defer d.mu.Unlock()
	out := make([]string, len(ids))
	copy(out, ids)
	sort.SliceStable(out, func(i, j int) bool {
		return d.entries[out[i]] < d.entries[out[j]]
	})
	return out
}


func rotateSequence(order []string, primary int) []string {
	if len(order) == 0 {
		return nil
	}
	out := make([]string, 0, len(order))
	for step := 1; step <= len(order); step++ {
		out = append(out, order[(primary+step)%len(order)])
	}
	return sortOrder(out)
}


func restorePrimary(controller *pump.Controller, pumpID string) error {
	if err := controller.Start(pumpID); err != nil {
		return err
	}
	return nil
}


func sortOrder(order []string) []string {
	out := make([]string, len(order))
	copy(out, order)
	return out
}


func stopPumpSafely(controller *pump.Controller, pumpID string) error {
	state := controller.State(pumpID)
	if state == model.PumpRunning || state == model.PumpStarting {
		return controller.Stop(pumpID)
	}
	return nil
}
