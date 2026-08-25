package model

import "fmt"

func (s Snapshot) Summary() map[string]int {
	return map[string]int{
		"stations": len(s.Stations),
		"overflow": s.OverflowCount(),
		"running":  s.RunningPumpCount(),
	}
}

func (s Snapshot) HealthyCount() int {
	count := 0
	for _, station := range s.Stations {
		if !station.Overflow {
			count++
		}
	}
	return count
}

func (s Snapshot) ElevatedCount() int {
	count := 0
	for _, station := range s.Stations {
		if station.LevelState.Elevated() {
			count++
		}
	}
	return count
}

func (s PumpStation) String() string {
	return fmt.Sprintf("%s level=%.2f state=%s overflow=%t pumps=%d", s.ID, s.Level, s.LevelState.String(), s.Overflow, len(s.Pumps))
}

func (s PumpStation) Elevated() bool {
	return s.LevelState.Elevated()
}

