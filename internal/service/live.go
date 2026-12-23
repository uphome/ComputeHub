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
	cancel         context.CancelFunc
	idle           map[int]int64
	noRetry        bool
	pending        bool
	savingPassword bool
}
type Live struct {
	mu          sync.RWMutex
	configMu    sync.Mutex
	path        string
	vault       vault
	loginErrors map[string]string
	profiles    []connection.Profile
	nodes       map[string]model.Node
	running     map[string]*worker
	stream      func(context.Context, connection.Profile, string, func(model.Node)) string
}

func NewLive(path string) (*Live, error) {
	ps, err := connection.Load(path)
	if err != nil {
		return nil, err
	}
	return &Live{
		path: path, vault: systemVault(), profiles: ps, stream: collector.Stream,
		loginErrors: map[string]string{}, nodes: map[string]model.Node{}, running: map[string]*worker{},
	}, nil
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
	var removed connection.Profile
	if remove != "" {
		found := false
		for i, p := range ps {
			if p.ID == remove {
				removed = p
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
		if !p.Valid() || p.Login != "" || p.NoRetry {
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
	if removed.Saved() && l.erase(removed) != nil {
		return "vault_failed"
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
	delete(l.loginErrors, id)
	if w := l.running[id]; w != nil {
		w.cancel()
		delete(l.running, id)
	}
	delete(l.nodes, id)
}
func (l *Live) Disconnect(id string) {
	l.configMu.Lock()
	defer l.configMu.Unlock()
	l.mu.Lock()
	defer l.mu.Unlock()
	l.stop(id)
}
func (l *Live) Close() {
	l.configMu.Lock()
	defer l.configMu.Unlock()
	l.mu.Lock()
	defer l.mu.Unlock()
	for id := range l.running {
		l.stop(id)
	}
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
			n = offline(n, "stale")
			n.Host, n.Port = p.Host, p.Port
		}
		n.CanSave, n.Login, n.Auto, n.NoRetry, n.LoginError = l.vault != nil, p.Login, p.Auto, p.NoRetry, l.loginErrors[p.ID]
		if w := l.running[p.ID]; w != nil {
			n.NoRetry = w.noRetry
		}
		n.GPUs = append([]model.GPU{}, n.GPUs...)
		s.Nodes = append(s.Nodes, n)
	}
	return s
}
