// Package store keeps a bounded ring of immutable snapshots.
package store

import (
	"computehub/internal/model"
	"sync"
)

type History struct {
	mu          sync.RWMutex
	buf         []model.Snapshot
	next, count int
	changed     chan struct{}
}

func New(limit int) *History {
	if limit < 1 {
		panic("non-positive history limit")
	}
	return &History{buf: make([]model.Snapshot, limit), changed: make(chan struct{})}
}
func (h *History) Add(s model.Snapshot) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.buf[h.next] = s
	h.next = (h.next + 1) % len(h.buf)
	h.count = min(h.count+1, len(h.buf))
	close(h.changed)
	h.changed = make(chan struct{})
}

// Watch returns the latest snapshot and a signal closed by the next write.
// Slow consumers skip intermediate frames without blocking ingestion.
func (h *History) Watch() (model.Snapshot, <-chan struct{}) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return h.buf[(h.next+len(h.buf)-1)%len(h.buf)], h.changed
}
func (h *History) Recent(limit int) []model.Snapshot {
	h.mu.RLock()
	defer h.mu.RUnlock()
	n := min(h.count, max(0, limit))
	out := make([]model.Snapshot, n)
	for i := range out {
		out[i] = h.buf[(h.next+len(h.buf)-n+i)%len(h.buf)]
	}
	return out
}
