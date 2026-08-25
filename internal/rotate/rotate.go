package rotate

import (
	"fmt"
	"sort"
	"sync"
	"time"

	"sewagepumpcontrol/internal/model"
	"sewagepumpcontrol/internal/pump"
)

type Rotator struct {
	mu         sync.Mutex
	stationID  string
	order      []string
	primary    int
	duty       map[string]bool
	log        *DutyLog
	wear       *Wear
	controller *pump.Controller
	now        func() time.Time
}

func NewRotator(stationID string, controller *pump.Controller) *Rotator {
	ids := make([]string, 0)
	for _, item := range controller.Pumps() {
		ids = append(ids, item.ID)
	}
	sort.Strings(ids)
	return &Rotator{
		stationID:  stationID,
		order:      ids,
		primary:    0,
		duty:       make(map[string]bool),
		log:        NewDutyLog(),
		wear:       NewWear(),
		controller: controller,
		now:        time.Now,
	}
}

func (r *Rotator) Primary() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.order) == 0 {
		return ""
	}
	return r.order[r.primary]
}

func (r *Rotator) Rotate() (string, error) {
	// Serialize rotations against each other and against concurrent start/stop
	// on the same station. The controller lock already makes stop-old +
	// start-next individually atomic; this rotator lock makes the *pair*
	// atomic and keeps r.primary/r.duty consistent across concurrent rotates.
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.order) == 0 {
		return "", model.ErrPumpNotFound
	}
	old := r.order[r.primary]
	r.primary = (r.primary + 1) % len(r.order)
	next := r.order[r.primary]
	r.duty[old] = false
	r.duty[next] = true
	r.log.Record(next)
	r.wear.Record(next)

	if err := stopPumpSafely(r.controller, old); err != nil {
		return next, err
	}
	if err := r.controller.Start(next); err != nil {
		return next, err
	}
	return next, nil
}

func (r *Rotator) Duty() map[string]bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]bool, len(r.duty))
	for id, on := range r.duty {
		out[id] = on
	}
	return out
}

func (r *Rotator) SwitchTo(newPrimary string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	old := r.order[r.primary]

	if err := stopPumpSafely(r.controller, old); err != nil {
		return err
	}
	if err := r.controller.Start(newPrimary); err != nil {
		if restoreErr := restorePrimary(r.controller, old); restoreErr != nil {
			return fmt.Errorf("switch failed and rollback failed: %v", restoreErr)
		}
		return err
	}

	for index, id := range r.order {
		if id == newPrimary {
			r.primary = index
		}
	}
	r.duty[old] = false
	r.duty[newPrimary] = true
	r.log.Record(newPrimary)
	r.wear.Record(newPrimary)
	return nil
}

func (r *Rotator) NextOrder() []string {
	return rotateSequence(r.order, r.primary)
}

func (r *Rotator) LeastUsed() string {
	if len(r.order) == 0 {
		return ""
	}
	return r.log.LeastUsed(r.order)
}

func (r *Rotator) MostWorn() string {
	if len(r.order) == 0 {
		return ""
	}
	return r.wear.MostWorn(r.order)
}

