package service

import (
	"computehub/internal/connection"
	"computehub/internal/model"
	"context"
	"path/filepath"
	"testing"
	"time"
)

func TestLiveIsolation(t *testing.T) {
	l, err := NewLive(filepath.Join(t.TempDir(), "servers.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	ps := []connection.Profile{{ID: "sample", Host: "localhost", Port: 22, User: "me"}}
	if l.Update(ps, "") != "" || l.Update(ps, "") != "duplicate" {
		t.Fatal("duplicate handling")
	}
	now := time.Now()
	ready := make(chan struct{})
	l.stream = func(ctx context.Context, p connection.Profile, pwd string, emit func(model.Node)) string {
		emit(model.Node{ID: p.ID, Online: true, SampledAt: now.UnixMilli(), Source: "nvml", GPUs: []model.GPU{{Total: 16384}}})
		close(ready)
		<-ctx.Done()
		emit(model.Node{ID: p.ID, Online: true})
		return "stopped"
	}
	if l.Connect("sample", "", "") != "" || l.Connect("sample", "", "") != "busy" {
		t.Fatal("duplicate sessions")
	}
	<-ready
	s := Prepare(l.Sample(now))
	if s.Summary.Free != 1 || s.Mock {
		t.Fatal(s)
	}
	if stale := Prepare(l.Sample(now.Add(13 * time.Second))); stale.Summary.Cards != 0 || stale.Nodes[0].Status != "stale" {
		t.Fatal(stale)
	}
	l.Disconnect("sample")
	if l.Sample(now).Nodes[0].Online {
		t.Fatal("stale worker")
	}
	if l.Update(nil, "sample") != "" || len(l.Profiles()) != 0 {
		t.Fatal("remove")
	}
}
