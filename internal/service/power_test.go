package service

import (
	"computehub/internal/model"
	"testing"
	"time"
)

func TestPowerCoverage(t *testing.T) {
	const at = 1000000
	n := model.Node{ID: "one", Online: true, Status: "online", Source: "nvml", SampledAt: at, Power: &model.Power{Source: "dcmi", MeasuredAt: at - 29900, Watts: 510}, Count: 2, GPUs: []model.GPU{{Index: 0, Watts: 40.1, Total: 1024}, {Index: 1, Watts: 80.2, Total: 1024}}}
	s := Prepare(model.Snapshot{At: at, Nodes: []model.Node{n}})
	if s.Summary.SystemWatts != 510 || s.Nodes[0].GPUWatts != 120.3 {
		t.Fatal(s.Summary)
	}
	o, err := OverviewFrom([]model.Snapshot{s}, time.UnixMilli(at+200))
	if err != nil || o.Nodes[0].Power.Reason != "stale" || o.Summary.SystemWatts != 0 || o.Nodes[0].GPUWatts == 0 || s.Nodes[0].Power.Watts != 510 {
		t.Fatal("expiry or history mutation")
	}
	other := n
	other.ID = "two"
	other.GPUs = []model.GPU{{Watts: 21}, {Index: 1}}
	other.Power = &model.Power{Source: "acpi", Watts: 200, MeasuredAt: at}
	incomplete := Prepare(model.Snapshot{At: at, Nodes: []model.Node{n, other}})
	if incomplete.Summary.Metered != 1 || incomplete.Summary.SystemWatts != 0 || incomplete.Nodes[1].GPUWatts != 0 {
		t.Fatal("partial total")
	}
	other.Online = false
	if Prepare(model.Snapshot{At: at, Nodes: []model.Node{other}}).Nodes[0].Power != nil {
		t.Fatal("offline power")
	}
}
