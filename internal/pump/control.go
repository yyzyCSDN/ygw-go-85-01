package pump

import (
	"sort"

	"sewagepumpcontrol/internal/model"
)

type Group struct {
	stationID string
	controller *Controller
	flow       *FlowModel
}

func NewGroup(stationID string, controller *Controller) *Group {
	return &Group{stationID: stationID, controller: controller, flow: NewFlowModel(1)}
}

func (g *Group) RunningIDs() []string {
	ids := make([]string, 0)
	for _, pump := range g.controller.Pumps() {
		if pump.State == model.PumpRunning {
			ids = append(ids, pump.ID)
		}
	}
	sort.Strings(ids)
	return ids
}

func (g *Group) Snapshot() []model.Pump {
	return g.controller.Pumps()
}

func (g *Group) RequiredPumps(level, startLevel float64) int {
	return g.flow.RequiredPumps(level, startLevel)
}

func (g *Group) Headroom(level, overflowLevel float64) float64 {
	return g.flow.Headroom(level, overflowLevel, len(g.RunningIDs()))
}

func rollbackStarted(controller *Controller, started []string) []string {
	var failed []string
	for _, id := range started {
		if err := controller.Stop(id); err != nil {
			failed = append(failed, id)
		}
	}
	return failed
}

func rollbackFailed(controller *Controller, failed []string) []string {
	var stopped []string
	for _, id := range failed {
		if err := controller.Stop(id); err == nil {
			stopped = append(stopped, id)
		}
	}
	return stopped
}
