package service

import (
	"computehub/internal/connection"
	"computehub/internal/model"
	"context"
	"time"
)

// A single worker owns all attempts for a user-initiated session. Credentials
// never enter profiles, published snapshots or the retry timer.
func (l *Live) monitor(ctx context.Context, w *worker, p connection.Profile, secret []byte) {
	defer w.cancel()
	defer clear(secret)
	first := true
	for ctx.Err() == nil {
		reason := l.stream(ctx, p, string(secret), func(n model.Node) {
			if first && n.Online {
				first = false
				if w.pending {
					l.remember(w, p, secret)
				}
			}
			l.publish(w, p.ID, n)
		})
		if reason == connection.Auth || reason == connection.HostKey {
			l.disableAuto(w, p.ID)
		}
		delay := l.interrupted(w, p.ID, reason)
		if delay == 0 {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(delay):
		}
		if !l.startRetry(w, p.ID) {
			return
		}
	}
}

// Caller holds the lock. Never update a record already visible to history.
func offline(n model.Node, status string) model.Node {
	last := n.LastSample
	if n.Online {
		last = &model.LastSample{SampledAt: n.SampledAt, CPU: n.CPU, RAM: n.RAM}
		for _, g := range n.GPUs {
			last.GPUUtil = append(last.GPUUtil, g.Util)
		}
	}
	return model.Node{ID: n.ID, Owner: n.Owner, Status: status, LastSample: last, Reconnect: n.Reconnect}
}

func (l *Live) interrupted(w *worker, id, reason string) time.Duration {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.running[id] != w {
		return 0
	}
	clear(w.idle)
	n := offline(l.nodes[id], reason)
	// Only an established, previously healthy session can enable retries.
	if w.noRetry || n.LastSample == nil || (reason != connection.Network && reason != "timeout") {
		delete(l.running, id)
		l.nodes[id] = n
		return 0
	}
	now := time.Now()
	r := model.Reconnect{LostAt: now.UnixMilli(), Reason: reason}
	if prev := n.Reconnect; prev != nil && prev.RecoveredAt == 0 {
		r.Attempts = prev.Attempts
		r.LostAt = prev.LostAt
	}
	delays := [...]time.Duration{5 * time.Second, 10 * time.Second, 30 * time.Second, time.Minute}
	delay := delays[min(r.Attempts, len(delays)-1)]
	r.NextAt = now.Add(delay).UnixMilli()
	n.Status = "retry_wait"
	n.Reconnect = &r
	l.nodes[id] = n
	return delay
}

func (l *Live) startRetry(w *worker, id string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.running[id] != w {
		return false
	}
	n := l.nodes[id]
	r := *n.Reconnect
	r.Attempts++
	r.NextAt = 0
	n.Reconnect = &r
	n.Status = "reconnecting"
	l.nodes[id] = n
	return true
}

func (l *Live) publish(w *worker, id string, n model.Node) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.running[id] != w {
		return
	}
	old := l.nodes[id]
	if old.SampledAt != 0 && n.SampledAt-old.SampledAt > expiry(old.Source) {
		clear(w.idle)
	}
	n.Reconnect = old.Reconnect
	if n.Reconnect != nil && n.Reconnect.RecoveredAt == 0 {
		r := *n.Reconnect
		r.RecoveredAt = n.SampledAt
		n.Reconnect = &r
	}
	for i, g := range n.GPUs {
		if isFree(g) {
			if w.idle[g.Index] == 0 {
				w.idle[g.Index] = n.SampledAt
			}
			n.GPUs[i].Seconds = int((n.SampledAt - w.idle[g.Index]) / 1000)
		} else {
			delete(w.idle, g.Index)
		}
	}
	l.nodes[id] = n
}
