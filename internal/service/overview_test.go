package service

import (
	"computehub/internal/model"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestOverview(t *testing.T) {
	now := time.UnixMilli(1000000)
	sample := func(age int64, util int) model.Snapshot {
		n := model.Node{ID: "node", Status: "online", Source: "nvml", Online: true, SampledAt: now.UnixMilli() - age, Owner: "private", Host: "private", GPUs: []model.GPU{{Index: 1, Util: util, Used: 5, Total: 8192, User: "private", Task: "private", Processes: []model.Process{{User: "private"}}}}}
		return Prepare(model.Snapshot{At: n.SampledAt, Nodes: []model.Node{n}})
	}
	frames := []model.Snapshot{sample(66000, 30), sample(56000, 10), sample(56000, 10)}
	for i := 46; i > 0; i -= 10 {
		frames = append(frames, sample(int64(i*1000), 10))
	}
	frames = append(frames, sample(0, 80))
	o, err := OverviewFrom(frames, now)
	if err != nil {
		t.Fatal(err)
	}
	c := o.Nodes[0].GPUs[0]
	if c.Minute.Samples != 7 || c.Minute.Mean != 20 || c.Window.Peak != 80 || c.Window.Samples != 8 || !c.Mine || c.Free != 8187 {
		t.Fatal(c)
	}
	b, _ := json.Marshal(o)
	if strings.Contains(string(b), "private") {
		t.Fatal("private info")
	}
	stale := sample(13000, 0)
	stale.At = now.UnixMilli()
	o, err = OverviewFrom([]model.Snapshot{stale}, now)
	if err != nil || o.Nodes[0].Status != "stale" || o.Summary.Cards != 0 || len(o.Nodes[0].GPUs) != 0 || !stale.Nodes[0].Online {
		t.Fatal(o)
	}
	mock := sample(0, 0)
	mock.Mock = true
	for _, f := range []model.Snapshot{mock, sample(6000, 0)} {
		if _, err := OverviewFrom([]model.Snapshot{f}, now); err == nil {
			t.Fatal("accepted mock or old snapshot")
		}
	}
}
