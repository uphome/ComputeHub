// Package service defines the shared resource policy for every consumer.
package service

import (
	"computehub/internal/model"
	"math"
)

const maxPowerAge = 30000

func freshPower(p *model.Power, now int64) *model.Power {
	if p != nil && p.Source != "" && (p.MeasuredAt <= 0 || now-p.MeasuredAt > maxPowerAge || p.MeasuredAt > now+1000) {
		return &model.Power{Reason: "stale"}
	}
	return p
}

// Prepare takes ownership of the sample. Do not mutate it after publishing.
func Prepare(s model.Snapshot) model.Snapshot {
	var out model.Summary
	for i := range s.Nodes {
		n := &s.Nodes[i]
		n.GPUWatts = 0
		if !n.Online {
			n.Power = nil
			n.GPUs = []model.GPU{}
			continue
		}
		out.Online++
		n.Power = freshPower(n.Power, s.At)
		if n.Power != nil && n.Power.Source == "dcmi" && n.Power.Watts > 0 {
			out.Metered++
			out.SystemWatts += n.Power.Watts
		}
		gpuTotal := 0.0
		complete := len(n.GPUs) == n.Count
		for _, g := range n.GPUs {
			if g.Watts <= 0 {
				complete = false
			}
			gpuTotal += g.Watts
		}
		if complete {
			n.GPUWatts = math.Round(gpuTotal*10) / 10
		}
		for j := range n.GPUs {
			g := &n.GPUs[j]
			if g.Total <= 0 || g.Used < 0 || g.Used > g.Total || g.Util < 0 || g.Util > 100 {
				g.State = "unknown"
				continue
			}
			out.Cards++
			out.Util += float64(g.Util)
			out.Used += g.Used
			out.Total += g.Total
			switch {
			case isFree(*g):
				g.State = "free"
				out.Free++
			case g.Util < 40 && g.Total-g.Used >= 8192:
				g.State = "shared"
				out.Shared++
			default:
				g.State = "busy"
			}
		}
	}
	if out.Metered != len(s.Nodes) {
		out.SystemWatts = 0
	}
	if out.Cards > 0 {
		out.Util /= float64(out.Cards)
	}
	s.Summary = out
	return s
}

func isFree(g model.GPU) bool {
	return len(g.Processes) == 0 && g.User == "" && g.Task == "" && g.Util == 0 && g.Used < 1024
}
