package record

import (
	"sync"

	"sewagepumpcontrol/internal/model"
)

type Journal struct {
	mu       sync.Mutex
	events   []model.RecordEvent
	capacity int
}

func NewJournal(capacity int) *Journal {
	if capacity <= 0 {
		capacity = 1024
	}
	return &Journal{capacity: capacity}
}

func (j *Journal) Append(event model.RecordEvent) {
	j.mu.Lock()
	j.events = append(j.events, event)
	if len(j.events) > j.capacity {
		j.events = j.events[len(j.events)-j.capacity:]
	}
	j.mu.Unlock()
}

func (j *Journal) Count() int {
	j.mu.Lock()
	defer j.mu.Unlock()
	return len(j.events)
}
