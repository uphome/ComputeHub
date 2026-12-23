package service

import (
	"computehub/internal/model"
	"errors"
	"math"
	"time"
)

// Overview is a positive allowlist. Never expose addresses, accounts, tasks
// or browser sessions to MCP. Node IDs may themselves be IP aliases.
type Overview struct {
	At      int64         `json:"at"`
	Mock    bool          `json:"mock"`
	Summary model.Summary `json:"summary"`
	Nodes   []NodeView    `json:"nodes"`
}
type NodeView struct {
	Power     *model.Power `json:"power,omitempty"`
	GPUWatts  float64      `json:"gpuWatts,omitempty"`
	ID        string       `json:"id"`
	Status    string       `json:"status"`
	Model     string       `json:"model,omitempty"`
	SampledAt int64        `json:"sampledAt,omitempty"`
	MaxAge    int64        `json:"maxAgeMs,omitempty"`
	Age       int64        `json:"ageMs,omitempty"`
	CPU       *int         `json:"cpuPct,omitempty"`
	RAM       *int         `json:"ramPct,omitempty"`
	GPUs      []CardView   `json:"gpus,omitempty"`
}
type CardView struct {
	Index     int    `json:"index"`
	State     string `json:"state"`
	Util      int    `json:"utilPct"`
	Total     int    `json:"totalMiB"`
	Free      int    `json:"freeMiB"`
	Processes int    `json:"processCount"`
	Mine      bool   `json:"mine,omitempty"`
	Idle      int    `json:"idleSeconds,omitempty"`
	Minute    Trend  `json:"last60s"`
	Window    Trend  `json:"last300s"`
}
type Trend struct {
	Mean    float64 `json:"meanPct"`
	Peak    int     `json:"peakPct"`
	Samples int     `json:"samples"`
}

func (t *Trend) add(util int) {
	t.Mean += float64(util)
	t.Samples++
	t.Peak = max(t.Peak, util)
}
func (t *Trend) finish() {
	if t.Samples > 0 {
		t.Mean = math.Round(10*t.Mean/float64(t.Samples)) / 10
	}
}

func (o Overview) Fresh(now int64) bool {
	if o.Mock || o.At <= 0 || now-o.At > 5000 || o.At-now > 1000 {
		return false
	}
	for _, n := range o.Nodes {
		if n.Power != nil && freshPower(n.Power, now) != n.Power {
			return false
		}
		if n.Status == "online" && (n.SampledAt <= 0 || n.SampledAt > now+1000 || now-n.SampledAt > n.MaxAge) {
			return false
		}
	}
	return true
}

// OverviewFrom scans backwards up to the last connection boundary.
// Repeated UI frames for a single probe response count once.
func OverviewFrom(history []model.Snapshot, now time.Time) (Overview, error) {
	unavailable := errors.New("real cache unavailable")
	if len(history) == 0 {
		return Overview{}, unavailable
	}
	latest := history[len(history)-1]
	out := Overview{At: latest.At, Mock: latest.Mock, Nodes: []NodeView{}}
	if !out.Fresh(now.UnixMilli()) {
		return Overview{}, unavailable
	}
	latest.Nodes = append([]model.Node(nil), latest.Nodes...)
	byID := map[string]map[int]*CardView{}
	for i := range latest.Nodes {
		n := &latest.Nodes[i]
		n.Power = freshPower(n.Power, now.UnixMilli())
		age := now.UnixMilli() - n.SampledAt
		if n.Online && (n.Status != "online" || n.SampledAt <= 0 || age > expiry(n.Source) || age < -1000) {
			n.Online = false
			n.Status = "stale"
		}
		n.GPUs = append([]model.GPU(nil), n.GPUs...)
	}
	latest = Prepare(latest)
	out.Summary = latest.Summary
	out.Summary.Util = math.Round(10*out.Summary.Util) / 10
	for _, n := range latest.Nodes {
		v := NodeView{ID: n.ID, Status: n.Status}
		if n.Online {
			v.Model = n.Model
			v.Power, v.GPUWatts = n.Power, n.GPUWatts
			v.CPU = &n.CPU
			v.RAM = &n.RAM
			v.SampledAt = n.SampledAt
			v.Age = max(0, now.UnixMilli()-n.SampledAt)
			v.MaxAge = expiry(n.Source)
			for _, g := range n.GPUs {
				if g.State == "unknown" {
					continue
				}
				c := CardView{Index: g.Index, State: g.State, Util: g.Util, Total: g.Total, Free: g.Total - g.Used, Processes: len(g.Processes), Mine: g.User != "" && g.User == n.Owner}
				if g.State == "free" {
					c.Idle = g.Seconds
				}
				v.GPUs = append(v.GPUs, c)
			}
			byID[n.ID] = map[int]*CardView{}
			for j := range v.GPUs {
				byID[n.ID][v.GPUs[j].Index] = &v.GPUs[j]
			}
		}
		out.Nodes = append(out.Nodes, v)
	}
	last := map[string]int64{}
	for i := len(history) - 1; i >= 0 && len(byID) > 0; i-- {
		s := history[i]
		if s.Mock {
			break
		}
		for _, n := range s.Nodes {
			cards := byID[n.ID]
			if cards == nil {
				continue
			}
			age := now.UnixMilli() - n.SampledAt
			if !n.Online || n.Status != "online" || age > 300000 || age < -1000 || last[n.ID] != 0 && (n.SampledAt > last[n.ID] || last[n.ID]-n.SampledAt > expiry(n.Source)) {
				delete(byID, n.ID)
				continue
			}
			if last[n.ID] == n.SampledAt {
				continue
			}
			last[n.ID] = n.SampledAt
			for _, g := range n.GPUs {
				c := cards[g.Index]
				if c == nil || g.State == "unknown" || g.Total != c.Total {
					continue
				}
				c.Window.add(g.Util)
				if age <= 60000 {
					c.Minute.add(g.Util)
				}
			}
		}
	}
	for _, n := range out.Nodes {
		for i := range n.GPUs {
			c := &n.GPUs[i]
			c.Window.finish()
			c.Minute.finish()
		}
	}
	return out, nil
}
