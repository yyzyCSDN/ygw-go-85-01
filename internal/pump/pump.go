package pump

import (
	"context"
	"fmt"
	"sync"
	"time"

	"sewagepumpcontrol/internal/model"
)

type Controller struct {
	mu             sync.Mutex
	stationID      string
	pumps          map[string]*model.Pump
	confirmTimeout time.Duration
	startFn        func(stationID, pumpID string) error
	confirmSource  func(pumpID string) <-chan bool
	onStartFailure func(stationID, pumpID string, err error)
	now            func() time.Time
}

func NewController(stationID string, pumpIDs []string) *Controller {
	c := &Controller{
		stationID:      stationID,
		pumps:          make(map[string]*model.Pump),
		confirmTimeout: 6 * time.Second,
		now:            time.Now,
	}
	for _, id := range pumpIDs {
		c.pumps[id] = &model.Pump{ID: id, StationID: stationID, State: model.PumpIdle}
	}
	return c
}

func (c *Controller) SetStartFn(fn func(stationID, pumpID string) error) {
	c.mu.Lock()
	c.startFn = fn
	c.mu.Unlock()
}

func (c *Controller) SetConfirmSource(fn func(pumpID string) <-chan bool) {
	c.mu.Lock()
	c.confirmSource = fn
	c.mu.Unlock()
}

func (c *Controller) SetStartFailureHandler(fn func(stationID, pumpID string, err error)) {
	c.mu.Lock()
	c.onStartFailure = fn
	c.mu.Unlock()
}

func (c *Controller) PumpPointers() []*model.Pump {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]*model.Pump, 0, len(c.pumps))
	for _, pump := range c.pumps {
		out = append(out, pump)
	}
	return out
}

func (c *Controller) Require(pumpID string) (*model.Pump, error) {
	pump, err := c.Get(pumpID)
	if err != nil {
		return nil, err
	}
	if pump == nil {
		return nil, model.ErrPumpNotFound
	}
	return pump, nil
}

func (c *Controller) SafeState(pumpID string) model.PumpState {
	pump, err := c.Require(pumpID)
	if err != nil {
		return model.PumpIdle
	}
	return pump.State
}

func (c *Controller) revertToIdleLocked(pumpID string) {
	if current, present := c.pumps[pumpID]; present && current.State == model.PumpStarting {
		current.State = model.PumpIdle
	}
}

func (c *Controller) markRunningLocked(pumpID string, now func() time.Time) {
	if current, present := c.pumps[pumpID]; present {
		current.State = model.PumpRunning
		current.StartedAt = now().UTC()
	}
}

func (c *Controller) Get(pumpID string) (*model.Pump, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	pump, ok := c.pumps[pumpID]
	if !ok {
		return nil, model.ErrPumpNotFound
	}
	clone := *pump
	return &clone, nil
}

func (c *Controller) State(pumpID string) model.PumpState {
	c.mu.Lock()
	defer c.mu.Unlock()
	pump, ok := c.pumps[pumpID]
	if !ok {
		return model.PumpIdle
	}
	return pump.State
}

func (c *Controller) Pumps() []model.Pump {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]model.Pump, 0, len(c.pumps))
	for _, pump := range c.pumps {
		out = append(out, *pump)
	}
	return out
}

func (c *Controller) Start(pumpID string) error {
	c.mu.Lock()
	pump, ok := c.pumps[pumpID]
	if !ok {
		c.mu.Unlock()
		return model.ErrPumpNotFound
	}
	if pump.State == model.PumpRunning {
		c.mu.Unlock()
		return nil
	}
	if !model.CanPumpTransition(pump.State, model.PumpStarting) {
		c.mu.Unlock()
		return model.ErrInvalidTransition
	}
	pump.State = model.PumpStarting
	confirmSource := c.confirmSource
	timeout := c.confirmTimeout
	startFn := c.startFn
	now := c.now
	c.mu.Unlock()

	confirmed, timedOut := awaitConfirm(confirmSource, pumpID, timeout)
	if timedOut || !confirmed {
		c.mu.Lock()
		c.revertToIdleLocked(pumpID)
		c.mu.Unlock()
		return model.ErrLevelTimeout
	}

	if startFn != nil {
		if err := startFn(c.stationID, pumpID); err != nil {
			c.mu.Lock()
			c.revertToIdleLocked(pumpID)
			handler := c.onStartFailure
			c.mu.Unlock()
			if handler != nil {
				handler(c.stationID, pumpID, err)
			}
			return fmt.Errorf("start pump %s: %w", pumpID, err)
		}
	}

	c.mu.Lock()
	c.markRunningLocked(pumpID, now)
	c.mu.Unlock()
	return nil
}

func (c *Controller) StartBatch(pumpIDs []string) error {
	started := make([]string, 0, len(pumpIDs))
	failed := make([]string, 0)
	for _, pumpID := range pumpIDs {
		if err := c.Start(pumpID); err != nil {
			failed = append(failed, pumpID)
			rolledBack := rollbackStarted(c, started)
			stoppedFailures := rollbackFailed(c, failed)
			if len(rolledBack) > 0 || len(stoppedFailures) > 0 {
				return fmt.Errorf("start batch failed and rollback incomplete: rolledBack=%v stoppedFailures=%v", rolledBack, stoppedFailures)
			}
			return fmt.Errorf("start batch: %w", err)
		}
		started = append(started, pumpID)
	}
	return nil
}

func (c *Controller) StartBatchContext(ctx context.Context, pumpIDs []string) error {
	started := make([]string, 0, len(pumpIDs))
	for _, pumpID := range pumpIDs {
		if err := c.startWithContext(ctx, pumpID); err != nil {
			failed := rollbackStarted(c, started)
			if ctx.Err() != nil {
				return fmt.Errorf("batch start canceled after %d pumps: %w", len(started), ctx.Err())
			}
			if len(failed) > 0 {
				return fmt.Errorf("start batch failed and rollback incomplete: %v", failed)
			}
			return err
		}
		started = append(started, pumpID)
	}
	return nil
}

func (c *Controller) startWithContext(ctx context.Context, pumpID string) error {
	c.mu.Lock()
	pump, ok := c.pumps[pumpID]
	if !ok {
		c.mu.Unlock()
		return model.ErrPumpNotFound
	}
	if pump.State == model.PumpRunning {
		c.mu.Unlock()
		return nil
	}
	pump.State = model.PumpStarting
	confirmSource := c.confirmSource
	timeout := c.confirmTimeout
	c.mu.Unlock()

	childCtx, cancel := deriveTimeoutContext(ctx, timeout)
	defer cancel()
	confirmed, timedOut := awaitConfirmContext(childCtx, confirmSource, pumpID)
	if timedOut || !confirmed {
		c.mu.Lock()
		c.revertToIdleLocked(pumpID)
		c.mu.Unlock()
		return model.ErrLevelTimeout
	}

	c.mu.Lock()
	c.markRunningLocked(pumpID, c.now)
	c.mu.Unlock()
	return nil
}

func (c *Controller) Stop(pumpID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	pump, ok := c.pumps[pumpID]
	if !ok {
		return model.ErrPumpNotFound
	}
	if !model.CanPumpTransition(pump.State, model.PumpStopped) {
		return model.ErrNotRunning
	}
	pump.State = model.PumpStopped
	return nil
}

