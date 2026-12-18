package service

import (
	"computehub/internal/model"
	"testing"
)

func TestPrepare(t *testing.T) {
	s := Prepare(model.Snapshot{Nodes: []model.Node{
		{Online: true, GPUs: []model.GPU{
			{Total: 16384}, {Total: 16384, Used: 8192, Util: 39, User: "a"},
			{Total: 16384, Used: 8192, Util: 40}, {Total: 16384, Task: "waiting"},
			{Total: 16384, Used: 17000}, {Total: 0}, {Total: 1024, Util: -1},
		}},
		{Online: false, GPUs: []model.GPU{{Total: 8192}}},
	}})
	for i, want := range []string{"free", "shared", "busy", "shared", "unknown", "unknown", "unknown"} {
		if got := s.Nodes[0].GPUs[i].State; got != want {
			t.Errorf("card %d: got %s, want %s", i, got, want)
		}
	}
	want := model.Summary{Online: 1, Cards: 4, Free: 1, Shared: 2, Used: 16384, Total: 65536, Util: 19.75}
	if s.Summary != want || len(s.Nodes[1].GPUs) != 0 {
		t.Fatalf("bad summary or stale card: %+v", s)
	}
	if Prepare(model.Snapshot{}).Summary != (model.Summary{}) {
		t.Error("empty cluster")
	}
}
