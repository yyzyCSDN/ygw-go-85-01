package overflow

import (
	"sync"
)

type Excluder interface {
	SetOverflow(stationID string, overflowing bool)
}

type Detector struct {
	mu        sync.Mutex
	threshold float64
	rate      float64
	overflow  map[string]bool
	excluder  Excluder
}

func NewDetector(threshold float64, excluder Excluder) *Detector {
	return &Detector{
		threshold: threshold,
		overflow:  make(map[string]bool),
		excluder:  excluder,
	}
}

func (d *Detector) Check(stationID string, level float64) bool {
	d.mu.Lock()
	overflowing := level >= d.threshold
	d.overflow[stationID] = overflowing
	d.mu.Unlock()
	if d.excluder != nil {
		d.excluder.SetOverflow(stationID, overflowing)
	}
	return overflowing
}

func (d *Detector) IsOverflowing(stationID string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.overflow[stationID]
}

