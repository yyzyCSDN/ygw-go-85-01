package rotate

import (
	"sort"
	"sync"
)

type Wear struct {
	mu     sync.Mutex
	cycles map[string]int
}

func NewWear() *Wear {
	return &Wear{cycles: make(map[string]int)}
}

func (w *Wear) Record(pumpID string) {
	w.mu.Lock()
	w.cycles[pumpID]++
	w.mu.Unlock()
}

func (w *Wear) Ranking(ids []string) []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]string, len(ids))
	copy(out, ids)
	sort.SliceStable(out, func(i, j int) bool {
		return w.cycles[out[i]] > w.cycles[out[j]]
	})
	return out
}

func (w *Wear) MostWorn(ids []string) string {
	ranking := w.Ranking(ids)
	if len(ranking) == 0 {
		return ""
	}
	return ranking[0]
}
