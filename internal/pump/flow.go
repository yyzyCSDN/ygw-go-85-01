package pump

import "math"

type FlowModel struct {
	capacityPerPump float64
}

func NewFlowModel(capacityPerPump float64) *FlowModel {
	if capacityPerPump <= 0 {
		capacityPerPump = 1
	}
	return &FlowModel{capacityPerPump: capacityPerPump}
}

func (f *FlowModel) Capacity(running int) float64 {
	if running <= 0 {
		return 0
	}
	return float64(running) * f.capacityPerPump
}

func (f *FlowModel) RequiredPumps(level, startLevel float64) int {
	excess := level - startLevel
	if excess <= 0 {
		return 0
	}
	return int(math.Ceil(excess / f.capacityPerPump))
}

func (f *FlowModel) Headroom(level, overflowLevel float64, running int) float64 {
	return (overflowLevel - level) - f.Capacity(running)
}

