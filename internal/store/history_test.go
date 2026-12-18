package store

import (
	"computehub/internal/model"
	"testing"
)

func TestWrapAndNotify(t *testing.T) {
	h := New(2)
	h.Add(model.Snapshot{At: 1})
	old, next := h.Watch()
	h.Add(model.Snapshot{At: 2})
	h.Add(model.Snapshot{At: 3})
	select {
	case <-next:
	default:
		t.Error("missing notification")
	}
	latest, _ := h.Watch()
	got := h.Recent(9)
	if old.At != 1 || len(got) != 2 || got[0].At != 2 || got[1].At != 3 || latest.At != 3 || h.Recent(1)[0].At != 3 {
		t.Fatal(got)
	}
}
