package model

type Snapshot struct {
	Stations map[string]PumpStation
}

func NewSnapshot() Snapshot {
	return Snapshot{Stations: make(map[string]PumpStation)}
}

func (s Snapshot) OverflowCount() int {
	count := 0
	for _, station := range s.Stations {
		if station.Overflow {
			count++
		}
	}
	return count
}

func (s Snapshot) RunningPumpCount() int {
	count := 0
	for _, station := range s.Stations {
		for _, pump := range station.Pumps {
			if pump.State == PumpRunning {
				count++
			}
		}
	}
	return count
}

