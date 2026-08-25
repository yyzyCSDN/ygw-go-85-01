package main

import (
	"math/rand"
	"time"
)

type Yard struct {
	system *System
	rand   *rand.Rand
}

func NewYard(system *System) *Yard {
	return &Yard{system: system, rand: rand.New(rand.NewSource(time.Now().UnixNano()))}
}

func (y *Yard) Simulate() {
	for _, stationID := range y.system.stationIDs {
		base := 2.0 + y.rand.Float64()*2.0
		_ = y.system.ReportLevel(stationID, base)
	}
}
