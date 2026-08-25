package level

import (
	"sort"
)

type HistoryPoint struct {
	Level float64
	At    int64
}

type History struct {
	points   []HistoryPoint
	capacity int
}

func NewHistory(capacity int) *History {
	if capacity <= 0 {
		capacity = 128
	}
	return &History{capacity: capacity}
}

func (h *History) Add(level float64, at int64) {
	h.points = append(h.points, HistoryPoint{Level: level, At: at})
	if len(h.points) > h.capacity {
		h.points = h.points[len(h.points)-h.capacity:]
	}
}

func (h *History) Recent(limit int) []HistoryPoint {
	if limit <= 0 || limit > len(h.points) {
		limit = len(h.points)
	}
	out := make([]HistoryPoint, limit)
	copy(out, h.points[len(h.points)-limit:])
	return out
}

func (h *History) MovingAverage(window int) float64 {
	if window <= 0 {
		return 0
	}
	points := h.Recent(window)
	if len(points) == 0 {
		return 0
	}
	var total float64
	for _, point := range points {
		total += point.Level
	}
	return total / float64(len(points))
}

func (h *History) Trend() float64 {
	points := h.Recent(0)
	if len(points) < 2 {
		return 0
	}
	first := points[0]
	last := points[len(points)-1]
	span := last.At - first.At
	if span <= 0 {
		return 0
	}
	return (last.Level - first.Level) / float64(span)
}

func (h *History) SortedLevels() []float64 {
	points := h.Recent(0)
	levels := make([]float64, len(points))
	for index, point := range points {
		levels[index] = point.Level
	}
	sort.Float64s(levels)
	return levels
}

func (h *History) Percentile(rank float64) float64 {
	levels := h.SortedLevels()
	if len(levels) == 0 {
		return 0
	}
	if rank <= 0 {
		return levels[0]
	}
	if rank >= 1 {
		return levels[len(levels)-1]
	}
	position := rank * float64(len(levels)-1)
	lower := int(position)
	upper := lower + 1
	if upper >= len(levels) {
		return levels[len(levels)-1]
	}
	fraction := position - float64(lower)
	return levels[lower] + fraction*(levels[upper]-levels[lower])
}
