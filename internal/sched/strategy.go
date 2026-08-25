package sched

type Strategy int

const (
	StrategySimple Strategy = iota
	StrategyHysteresis
	StrategyPriority
)

func (s Strategy) String() string {
	switch s {
	case StrategyHysteresis:
		return "hysteresis"
	case StrategyPriority:
		return "priority"
	default:
		return "simple"
	}
}

func (s *Scheduler) Strategy() Strategy {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.strategy
}

func (s *Scheduler) Overview() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	starting := 0
	stopping := 0
	holding := 0
	excluded := 0
	for _, entry := range s.table {
		switch entry.Action {
		case "start":
			starting++
		case "stop":
			stopping++
		case "exclude":
			excluded++
		default:
			holding++
		}
	}
	return map[string]int{
		"stations": len(s.table),
		"start":    starting,
		"stop":     stopping,
		"hold":     holding,
		"exclude":  excluded,
		"version":  s.version,
	}
}
