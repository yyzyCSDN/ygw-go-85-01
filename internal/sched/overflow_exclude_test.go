package sched

import (
	"sync"
	"testing"

	"sewagepumpcontrol/internal/model"
)

func newTestScheduler() *Scheduler {
	thresholds := model.Thresholds{Start: 3.5, Stop: 1.5, Overflow: 4.5}
	return NewScheduler(thresholds, nil)
}

// 溢流期间单站规划应把该泵站排除,而不是依据高液位下发 start。
func TestApplyLevelExcludesOverflowStation(t *testing.T) {
	s := newTestScheduler()

	// 标记溢流,再以高于溢流阈值的液位规划:正常情况下会判为 start,
	// 但溢流标志应使其被排除。
	s.SetOverflow("station-a", true)
	s.ApplyLevel("station-a", 5.0)

	entry, ok := s.Entry("station-a")
	if !ok {
		t.Fatal("expected dispatch entry for station-a")
	}
	if entry.Action != "exclude" {
		t.Fatalf("overflow station action = %s, want exclude", entry.Action)
	}

	// 溢流解除后,相同高液位应恢复为正常的 start 调度。
	s.SetOverflow("station-a", false)
	s.ApplyLevel("station-a", 4.0)
	entry, _ = s.Entry("station-a")
	if entry.Action != "start" {
		t.Fatalf("recovered station action = %s, want start", entry.Action)
	}
}

// 全站下发(Dispatch)在溢流期间应跳过溢流泵站,不下发启停动作。
func TestDispatchSkipsOverflowStation(t *testing.T) {
	s := newTestScheduler()
	s.ApplyLevel("station-a", 4.0) // 高液位 -> start
	s.ApplyLevel("station-b", 1.0) // 低液位 -> stop

	// station-a 触发溢流:下发时不应再对它规划 start。
	s.SetOverflow("station-a", true)
	entries := s.Dispatch()

	byStation := make(map[string]string, len(entries))
	for _, e := range entries {
		byStation[e.StationID] = e.Action
	}
	if byStation["station-a"] != "exclude" {
		t.Fatalf("dispatch overflow station action = %s, want exclude", byStation["station-a"])
	}
	// 未溢流的 station-b 仍按液位正常调度。
	if byStation["station-b"] != "stop" {
		t.Fatalf("dispatch non-overflow station action = %s, want stop", byStation["station-b"])
	}
}

// 调度(规划/下发)与溢流标志写入来自不同 goroutine 时不应产生 data race,
// 且溢流泵站始终被排除。配合 -race 运行验证。
func TestSetOverflowConcurrentWithDispatchNoRace(t *testing.T) {
	s := newTestScheduler()
	s.ApplyLevel("station-a", 5.0)

	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.SetOverflow("station-a", true)
			s.Dispatch()
			s.SetOverflow("station-a", false)
			s.ApplyLevel("station-a", 4.0)
		}()
	}
	wg.Wait()

	// 最终落点:无论怎样交错,溢流被置真后规划必为 exclude。
	s.SetOverflow("station-a", true)
	s.ApplyLevel("station-a", 5.0)
	entry, _ := s.Entry("station-a")
	if entry.Action != "exclude" {
		t.Fatalf("final overflow station action = %s, want exclude", entry.Action)
	}
}
