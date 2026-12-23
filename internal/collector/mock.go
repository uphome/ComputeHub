// Package collector produces owned snapshots. No network access is needed for Mock.
package collector

import (
	"computehub/internal/model"
	"math"
	"time"
)

type Source interface {
	Sample(time.Time) model.Snapshot
}
type Mock struct{ Start time.Time }

var inventory = []struct {
	id, model      string
	size, cpu, ram int
	layout         string // F available, S low load, M own task, B occupied, - offline
}{
	{"atlas-01", "H100", 80, 63, 74, "MMFSBBFB"},
	{"atlas-02", "A100", 80, 42, 58, "BFFSFBBS"},
	{"orion-01", "RTX 4090", 24, 77, 83, "BMBF"},
	{"orion-02", "RTX 4090", 24, 26, 42, "FSFB"},
	{"nova-01", "L40S", 48, 57, 61, "BBSM"},
	{"nova-02", "A100", 40, 0, 0, "----"},
}
var users = []string{"chen", "aria", "lin", "alex", "yuki"}
var tasks = []string{"llama3-finetune", "vllm-serve", "sdxl-train", "clip-eval", "qwen-pretrain"}

func wave(t float64, seed int) float64 {
	k := float64(seed)
	return .45*math.Sin(t/9+k*.12) + .28*math.Sin(t/3.6+k*.6) + .17*math.Cos(t/1.7+k) + .1*math.Sin(t*2+k)
}
func (m Mock) Sample(at time.Time) model.Snapshot {
	t := float64(at.Unix())
	s := model.Snapshot{At: at.UnixMilli(), Mock: true, Owner: "me"}
	for i, r := range inventory {
		n := model.Node{ID: r.id, Model: r.model, Count: len(r.layout), Online: r.layout[0] != '-', GPUs: []model.GPU{}}
		if n.Online {
			n.CPU = r.cpu + int(16*wave(t, i*5))
			n.RAM = r.ram + int(6*wave(t/4, i*6))
			for j, kind := range r.layout {
				k := i*9 + j
				w := wave(t, k)
				// Correlated training phases make GPU load move independently of VRAM.
				load := 0.65*wave(t, 0) + 0.35*w
				g := model.GPU{Index: j, Total: r.size * 1024, Seconds: 900 + (k*919)%15500 + int(at.Sub(m.Start).Seconds())}
				if kind != 'F' {
					g.User = users[k%len(users)]
					g.Task = tasks[k%len(tasks)]
					g.Util = min(100, 67+k%12+int(32*load))
					g.Used = g.Total * (68 + (k*7)%22 + int(8*wave(t/2, 4))) / 100
					if kind == 'S' {
						g.Util = 19 + int(17*load)
						g.Used = g.Total * (22 + k%17 + int(5*w)) / 100
					}
					if kind == 'M' {
						g.User = s.Owner
						g.Task = "qwen-lora"
						if k == 0 {
							g.Processes = []model.Process{
								{User: g.User, Task: g.Task, Seconds: g.Seconds},
								{User: "chen", Task: "python", Seconds: g.Seconds + 1620},
							}
						}
					}
				}
				g.Watts = float64(26 + 3*g.Util)
				n.GPUs = append(n.GPUs, g)
			}
			watts := float64(155 + n.CPU*2)
			for _, g := range n.GPUs {
				watts += g.Watts
			}
			n.Power = &model.Power{Source: "dcmi", Watts: watts, MeasuredAt: s.At}
			if i == 2 {
				n.Power = &model.Power{Source: "acpi", Watts: watts, MeasuredAt: s.At, Reason: "no_tool"}
			}
			if i == 3 {
				n.Power = &model.Power{Reason: "permission"}
			}
		}
		s.Nodes = append(s.Nodes, n)
	}
	return s
}
