// Package service defines the shared resource policy for every consumer.
package service

import "computehub/internal/model"

// Prepare takes ownership of the sample. Do not mutate it after publishing.
func Prepare(s model.Snapshot) model.Snapshot {
	var out model.Summary
	for i := range s.Nodes {
		n := &s.Nodes[i]
		if !n.Online {
			n.GPUs = []model.GPU{}
			continue
		}
		out.Online++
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
	if out.Cards > 0 {
		out.Util /= float64(out.Cards)
	}
	s.Summary = out
	return s
}

func isFree(g model.GPU) bool {
	return len(g.Processes) == 0 && g.User == "" && g.Task == "" && g.Util == 0 && g.Used < 1024
}
