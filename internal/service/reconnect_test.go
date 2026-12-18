package service

import (
	"computehub/internal/connection"
	"computehub/internal/model"
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

func retryFixture(t *testing.T) *Live {
	t.Helper()
	l, err := NewLive(filepath.Join(t.TempDir(), "servers.json"))
	if err != nil {
		t.Fatal(err)
	}
	if c := l.Update([]connection.Profile{{ID: "sample", Host: "localhost", Port: 22, User: "tester"}}, ""); c != "" {
		t.Fatal(c)
	}
	return l
}

func frame() model.Node {
	return model.Node{ID: "sample", Online: true, Status: "online", SampledAt: time.Now().UnixMilli(), Source: "nvml", GPUs: []model.GPU{{Total: 4096}}}
}

func TestBackoffAndRecovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := retryFixture(t)
		defer l.Close()
		var calls atomic.Int32
		drop := make(chan struct{})
		l.stream = func(ctx context.Context, p connection.Profile, pass string, emit func(model.Node)) string {
			call := calls.Add(1)
			if pass != "fixture" {
				t.Error("missing session credential")
			}
			switch call {
			case 1:
				emit(frame())
				return "timeout"
			case 6:
				emit(frame())
				select {
				case <-drop:
				case <-ctx.Done():
				}
			}
			return connection.Network
		}
		if l.Connect("sample", "", "fixture") != "" {
			t.Fatal("connect")
		}
		synctest.Wait()
		first := l.Sample(time.Now()).Nodes[0]
		for i, seconds := range []int{5, 10, 30, 60, 60} {
			s := Prepare(l.Sample(time.Now()))
			n := s.Nodes[0]
			if n.Status != "retry_wait" || n.Online || n.LastSample == nil || len(n.GPUs) > 0 || s.Summary.Cards != 0 || n.Reconnect.Attempts != i || n.Reconnect.NextAt-s.At != int64(seconds*1000) {
				t.Fatal(n)
			}
			v, err := OverviewFrom([]model.Snapshot{s}, time.Now())
			if err != nil || len(v.Nodes[0].GPUs) != 0 || v.Nodes[0].CPU != nil {
				t.Fatal("historical data in MCP")
			}
			if l.Connect("sample", "", "") != "busy" {
				t.Fatal("duplicate connection")
			}
			time.Sleep(time.Duration(seconds)*time.Second - time.Millisecond)
			synctest.Wait()
			if int(calls.Load()) != i+1 {
				t.Fatal("early retry")
			}
			time.Sleep(time.Millisecond)
			synctest.Wait()
		}
		n := l.Sample(time.Now()).Nodes[0]
		if !n.Online || n.LastSample != nil || n.GPUs[0].Seconds != 0 || n.Reconnect.Attempts != 5 || n.Reconnect.RecoveredAt == 0 || first.Reconnect.Attempts != 0 || first.Reconnect.Reason != "timeout" {
			t.Fatal("invalid recovery or history mutated")
		}
		close(drop)
		synctest.Wait()
		s := l.Sample(time.Now())
		if s.Nodes[0].Reconnect.NextAt-s.At != 5000 {
			t.Fatal("backoff not reset")
		}
	})
}

func TestRetryStops(t *testing.T) {
	for _, stop := range []string{"disconnect", "remove", "close", connection.Auth, connection.HostKey, connection.Probe, "invalid_data", "first_failure"} {
		t.Run(stop, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				l := retryFixture(t)
				defer l.Close()
				calls := 0
				l.stream = func(ctx context.Context, p connection.Profile, pass string, emit func(model.Node)) string {
					calls++
					if calls == 1 {
						if stop != "first_failure" {
							emit(frame())
						}
						return connection.Network
					}
					return stop
				}
				if l.Connect("sample", "", "") != "" {
					t.Fatal("connect")
				}
				synctest.Wait()
				want := 1
				switch stop {
				case "disconnect":
					l.Disconnect("sample")
				case "remove":
					if l.Update(nil, "sample") != "" {
						t.Fatal("remove")
					}
				case "close":
					l.Close()
				case "first_failure":
				default:
					want = 2
				}
				time.Sleep(3 * time.Minute)
				synctest.Wait()
				if calls != want || len(l.running) != 0 {
					t.Fatal("unexpected retries", calls)
				}
				if want == 2 && l.Sample(time.Now()).Nodes[0].Status != stop {
					t.Fatal("missing terminal error")
				}
			})
		})
	}
}

func TestCancelDuringRetry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := retryFixture(t)
		defer l.Close()
		calls := 0
		l.stream = func(ctx context.Context, p connection.Profile, pass string, emit func(model.Node)) string {
			calls++
			if calls == 2 {
				<-ctx.Done()
			}
			emit(frame())
			return connection.Network
		}
		l.Connect("sample", "", "")
		time.Sleep(6 * time.Second)
		synctest.Wait()
		if l.Sample(time.Now()).Nodes[0].Status != "reconnecting" {
			t.Fatal("expected retry")
		}
		l.Disconnect("sample")
		time.Sleep(time.Minute)
		synctest.Wait()
		if calls != 2 || l.Sample(time.Now()).Nodes[0].Status != "disconnected" {
			t.Fatal("late frame revived session")
		}
	})
}
