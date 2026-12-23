package service

import (
	"computehub/internal/model"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestPerCardPower(t *testing.T) {
	now := time.UnixMilli(1000000)
	n := model.Node{ID: "demo", Online: true, Status: "online", Source: "nvml", SampledAt: now.UnixMilli(), Count: 2,
		GPUs: []model.GPU{{Index: 2, Watts: 115.7, Total: 1024}, {Index: 4, Total: 1024}}}
	s := Prepare(model.Snapshot{At: now.UnixMilli(), Nodes: []model.Node{n}})
	o, err := OverviewFrom([]model.Snapshot{s}, now)
	if err != nil {
		t.Fatal(err)
	}
	cards := o.Nodes[0].GPUs
	if len(cards) != 2 || cards[0].Index != 2 || cards[0].Watts != 115.7 || cards[1].Watts != 0 {
		t.Fatal(cards)
	}
	for _, value := range []any{s, o} {
		b, err := json.Marshal(value)
		if err != nil || strings.Count(string(b), `"watts":`) != 1 || strings.Contains(string(b), `"power":`) {
			t.Fatal(string(b), err)
		}
	}
}
