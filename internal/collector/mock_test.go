package collector_test

import (
	"computehub/internal/collector"
	"computehub/internal/service"
	"testing"
	"time"
)

func TestMockSharedProcessList(t *testing.T) {
	start := time.Unix(1797541199, 0)
	s := collector.Mock{Start: start}.Sample(start)
	g := s.Nodes[0].GPUs[0]
	if len(g.Processes) != 2 {
		t.Fatal("expected two processes on the demo card")
	}
	own, other := g.Processes[0], g.Processes[1]
	if own.User != s.Owner || own.User != g.User || own.Task != g.Task || own.Seconds != g.Seconds || other.User == own.User || other.User == "" || other.Task == "" || other.Seconds == own.Seconds {
		t.Fatal("demo should distinguish the owner from the other process")
	}
}

func TestDeterministicMock(t *testing.T) {
	start := time.Unix(1797541199, 0)
	m := collector.Mock{Start: start}
	for i := -299; i < 600; i++ {
		at := start.Add(time.Duration(i) * time.Second)
		s := service.Prepare(m.Sample(at))
		if !s.Mock || s.At != at.UnixMilli() || len(s.Nodes) != 6 || s.Summary.Online != 5 || s.Summary.Cards != 28 || s.Summary.Free != 8 || s.Summary.Shared < 5 || s.Summary.Shared > 20 {
			t.Fatalf("bad fixture at %v: %+v", at, s.Summary)
		}
		if s.Nodes[0].GPUs[0].Seconds != 900+i {
			t.Fatal("duration reset")
		}
		if service.Prepare(m.Sample(at)).Summary != s.Summary {
			t.Fatal("non-deterministic mock")
		}
	}
}
