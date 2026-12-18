package service

import (
	"computehub/internal/collector"
	"computehub/internal/connection"
	"computehub/internal/model"
	"context"
	"strings"
	"sync"
	"time"
)

type worker struct {
	cancel context.CancelFunc
	idle   map[int]int64
}
type Live struct {
	mu       sync.RWMutex
	configMu sync.Mutex
	path     string
	profiles []connection.Profile
	nodes    map[string]model.Node
	running  map[string]*worker
	stream   func(context.Context, connection.Profile, string, func(model.Node)) string
}

func NewLive(path string) (*Live, error) {
	ps, err := connection.Load(path)
	if err != nil {
		return nil, err
	}
	return &Live{path: path, profiles: ps, nodes: map[string]model.Node{}, running: map[string]*worker{}, stream: collector.Stream}, nil
}
func (l *Live) Profiles() []connection.Profile {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return append([]connection.Profile{}, l.profiles...)
}

// Update writes the new profile list before publishing it. Never hold the data lock during disk I/O.
func (l *Live) Update(add []connection.Profile, remove string) string {
	l.configMu.Lock()
	defer l.configMu.Unlock()
	ps := l.Profiles()
	if remove != "" {
		found := false
		for i, p := range ps {
			if p.ID == remove {
				ps = append(ps[:i], ps[i+1:]...)
				found = true
				break
			}
		}
		if !found {
			return "missing"
		}
	}
	for _, p := range add {
		if !p.Valid() {
			return "invalid"
		}
		for _, old := range ps {
			if strings.EqualFold(old.ID, p.ID) || (strings.EqualFold(old.Host, p.Host) && old.Port == p.Port) {
				return "duplicate"
			}
		}
		ps = append(ps, p)
	}
	if len(ps) > 128 {
		return "limit"
	}
	if connection.Save(l.path, ps) != nil {
		return "save_failed"
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if remove != "" {
		l.stop(remove)
	}
	l.profiles = ps
	return ""
}
func (l *Live) stop(id string) {
	if w := l.running[id]; w != nil {
		w.cancel()
		delete(l.running, id)
	}
	delete(l.nodes, id)
}
func (l *Live) Disconnect(id string) { l.mu.Lock(); defer l.mu.Unlock(); l.stop(id) }
func (l *Live) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	for id := range l.running {
		l.stop(id)
	}
}
func (l *Live) Connect(id, user, password string) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.running[id] != nil {
		return "busy"
	}
	var p connection.Profile
	for _, v := range l.profiles {
		if v.ID == id {
			p = v
			break
		}
	}
	if user != "" {
		p.User = user
	}
	if !p.Valid() {
		return "invalid"
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := &worker{cancel: cancel, idle: map[int]int64{}}
	l.running[id] = w
	l.nodes[id] = model.Node{ID: id, Status: "connecting", Owner: p.User}
	go func() {
		defer cancel()
		reason := l.stream(ctx, p, password, func(n model.Node) {
			l.mu.Lock()
			defer l.mu.Unlock()
			if l.running[id] != w {
				return
			}
			if old := l.nodes[id]; old.SampledAt != 0 && n.SampledAt-old.SampledAt > expiry(old.Source) {
				clear(w.idle)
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
		})
		l.mu.Lock()
		defer l.mu.Unlock()
		if l.running[id] != w {
			return
		}
		delete(l.running, id)
		l.nodes[id] = model.Node{ID: id, Status: reason, Owner: p.User}
	}()
	return ""
}
func expiry(source string) int64 {
	if source == "smi" {
		return 30000
	}
	return 12000
}
func (l *Live) Sample(t time.Time) model.Snapshot {
	l.mu.RLock()
	defer l.mu.RUnlock()
	s := model.Snapshot{At: t.UnixMilli(), Nodes: []model.Node{}}
	for _, p := range l.profiles {
		n, ok := l.nodes[p.ID]
		if !ok {
			n = model.Node{ID: p.ID, Owner: p.User, Status: "disconnected"}
		}
		n.Host = p.Host
		n.Port = p.Port
		if n.Online && s.At-n.SampledAt > expiry(n.Source) {
			n.Online = false
			n.Status = "stale"
		}
		n.GPUs = append([]model.GPU{}, n.GPUs...)
		s.Nodes = append(s.Nodes, n)
	}
	return s
}
