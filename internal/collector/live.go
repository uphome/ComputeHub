package collector

import (
	"bufio"
	"computehub/internal/connection"
	"computehub/internal/model"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

//go:embed probe.py
var probe string

// Decode into pointer fields so null and missing numbers cannot produce a free card.
type cardReport struct {
	Watts     json.RawMessage
	Index     *int
	Name      string
	Util      *int
	Used      *int `json:"usedMiB"`
	Total     *int `json:"totalMiB"`
	Processes *[]model.Process
}
type report struct {
	Power    json.RawMessage
	Probe    *model.ProbeStats
	CPU, RAM *int
	Source   string
	GPUs     []cardReport
}

func valid(v *int, max int) bool { return v != nil && *v >= 0 && *v <= max }
func decode(data []byte, owner string) (model.Node, bool) {
	var r report
	var n model.Node
	if json.Unmarshal(data, &r) != nil || !valid(r.CPU, 100) || !valid(r.RAM, 100) || len(r.GPUs) < 1 || len(r.GPUs) > 128 || (r.Source != "nvml" && r.Source != "smi") {
		return n, false
	}
	n = model.Node{Owner: owner, CPU: *r.CPU, RAM: *r.RAM, Online: true, Count: len(r.GPUs), Source: r.Source, Status: "online"}
	if p := r.Probe; p != nil && p.Seconds >= 1 && p.Samples > 0 && p.CPU >= 0 && p.Peak > 0 && p.Mean >= 0 {
		n.Probe = p
	}
	n.Power = decodePower(r.Power, time.Now().UnixMilli())
	seen := map[int]bool{}
	names := []string{}
	for _, v := range r.GPUs {
		if !valid(v.Index, 1023) || seen[*v.Index] || !valid(v.Util, 100) || !valid(v.Total, 1<<30) || *v.Total == 0 || !valid(v.Used, *v.Total) || v.Processes == nil || v.Name == "" {
			return n, false
		}
		seen[*v.Index] = true
		name := strings.TrimPrefix(v.Name, "NVIDIA ")
		if len(names) == 0 || names[len(names)-1] != name {
			names = append(names, name)
		}
		g := model.GPU{Index: *v.Index, Util: *v.Util, Used: *v.Used, Total: *v.Total, Processes: *v.Processes}
		var watts float64
		if json.Unmarshal(v.Watts, &watts) == nil && watts > 0 && watts <= 5000 {
			g.Watts = watts
		}
		for _, pr := range g.Processes {
			if pr.User == "" || pr.Task == "" || pr.Seconds < 0 {
				return n, false
			}
			if g.User == "" || pr.User == owner {
				g.User = pr.User
				g.Task = pr.Task
				g.Seconds = pr.Seconds
			}
		}
		n.GPUs = append(n.GPUs, g)
	}
	n.Model = strings.Join(names, " / ")
	return n, true
}

// Invalid optional telemetry must not interrupt monitoring or expose raw
// firmware output. Convert relative sample age to the dashboard clock.
func decodePower(raw json.RawMessage, now int64) *model.Power {
	if len(raw) == 0 {
		return nil
	}
	var p struct {
		Source, Reason string
		Watts          float64
		AgeMs          *int64
	}
	failed := &model.Power{Reason: "failed"}
	if json.Unmarshal(raw, &p) != nil {
		return failed
	}
	switch p.Reason {
	case "", "no_device", "permission", "no_tool", "inactive", "failed", "probing", "ambiguous":
	default:
		return failed
	}
	if p.Source == "" && p.Reason != "" {
		return &model.Power{Reason: p.Reason}
	}
	if p.Source != "dcmi" && p.Source != "acpi" && p.Source != "hwmon" {
		return failed
	}
	if p.Watts <= 0 || p.Watts >= 65535 || p.AgeMs == nil || *p.AgeMs < 0 || (p.Source == "dcmi" && p.Reason != "") {
		return failed
	}
	return &model.Power{Source: p.Source, Watts: p.Watts, MeasuredAt: now - *p.AgeMs, Reason: p.Reason}
}

// Stream opens a single SSH session. No temp files, persistent daemon or remote listener.
func Stream(parent context.Context, p connection.Profile, password string, publish func(model.Node)) string {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	command := fmt.Sprintf("exec python3 -I -B -S -u -c 'import sys;source=sys.stdin.buffer.read(%d);print(1);exec(source)'", len(probe))
	timeout := time.AfterFunc(32*time.Second, cancel)
	defer timeout.Stop()
	pipes, reason := connection.Open(ctx, p, password, command)
	password = ""
	if reason != "" {
		return reason
	}
	defer pipes.In.Close()
	wait := func() string {
		reason := pipes.Wait()
		if ctx.Err() != nil && reason != connection.Auth && reason != connection.HostKey {
			return "timeout"
		}
		return reason
	}
	// Cancel before waiting on protocol errors. Let OpenSSH report auth failures on EOF.
	scan := bufio.NewScanner(pipes.Out)
	scan.Buffer(make([]byte, 4096), 512*1024)
	if _, err := io.WriteString(pipes.In, probe); err != nil {
		return wait()
	}
	// Wait for the Python bootstrap to consume exactly len(probe) bytes.
	// Shell banners can precede the ready marker.
	ready := false
	for i := 0; i < 16 && scan.Scan(); i++ {
		if scan.Text() == "1" {
			ready = true
			break
		}
	}
	if !ready {
		return wait()
	}
	var stats *model.ProbeStats
	bytes := 0
	for {
		if _, err := io.WriteString(pipes.In, "?"); err != nil {
			return wait()
		}
		if !scan.Scan() {
			return wait()
		}
		n, ok := decode(scan.Bytes(), p.User)
		if !ok {
			cancel()
			pipes.Wait()
			return "invalid_data"
		}
		if stats == nil || !stats.Done {
			bytes += len(scan.Bytes()) + 2 // request and JSON line ending, excludes SSH framing
			if n.Probe != nil {
				stats = n.Probe
				stats.BytesPerSec = bytes / stats.Seconds
			}
		}
		n.Probe = stats
		n.ID = p.ID
		n.SampledAt = time.Now().UnixMilli()
		publish(n)
		interval := 3 * time.Second
		if n.Source == "smi" {
			interval = 12 * time.Second
		}
		// Give a short network outage time to heal. The service independently
		// expires stale samples much earlier, even while SSH is still open.
		timeout.Reset(interval + 30*time.Second)
		select {
		case <-ctx.Done():
			pipes.Wait()
			return "timeout"
		case <-time.After(interval):
		}
	}
}
