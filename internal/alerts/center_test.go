package alerts

import (
	"computehub/internal/model"
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func frame(sec int, status, state string) model.Snapshot {
	at := int64(sec+100) * 1000
	return model.Snapshot{At: at, Nodes: []model.Node{{ID: "demo", SampledAt: at, Online: status == "online", Status: status, GPUs: []model.GPU{{Index: 0, State: state, Temperature: 55}, {Index: 1, State: state, Temperature: 95}}}}}
}
func watch(t *testing.T, c *Center, g int) {
	t.Helper()
	if e := c.Change("watch", Card{"demo", g}, 0, frame(0, "online", "busy")); e != "" {
		t.Fatal(e)
	}
}
func TestFreeAndPersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "alerts.json")
	c := New(path)
	watch(t, c, 0)
	watch(t, c, 0)
	c = New(path)
	if len(c.View().Cards) != 1 {
		t.Fatal("duplicate or lost subscription")
	}
	c.Observe(frame(0, "online", "free"))
	c.Observe(frame(20, "online", "free"))
	c.Observe(frame(22, "online", "busy"))
	c.Observe(frame(25, "online", "free"))
	c.Observe(frame(28, "online", "shared"))
	s := frame(31, "online", "free")
	c.Observe(s)
	s.At += 14000
	c.Observe(s)
	if len(c.View().Events) != 0 {
		t.Fatal("duplicate sample or unsubscribed GPU")
	}
	c.Observe(frame(46, "online", "free"))
	c.Observe(frame(59, "online", "free"))
	if len(c.View().Events) != 1 || c.View().Events[0].Kind != "free" {
		t.Fatal(c.View())
	}
	c.Change("unwatch", Card{"demo", 0}, 0, s)
	if len(New(path).View().Cards) > 0 {
		t.Fatal("unsubscribe lost")
	}
}
func TestOutage(t *testing.T) {
	c := New("")
	watch(t, c, 0)
	watch(t, c, 1)
	for i, status := range []string{"unreachable", "unreachable", "online", "retry_wait", "online", "disconnected", "disconnected", "online", "stale", "reconnecting", "retry_wait", "retry_wait"} {
		c.Observe(frame(i*10, status, "busy"))
	}
	if c.View().Unread != 1 || c.View().Events[0].Kind != "offline" {
		t.Fatal(c.View())
	}
	c.Observe(frame(120, "online", "free"))
	c.Observe(frame(131, "online", "free"))
	if c.View().Unread != 1 {
		t.Fatal("free after unknown gap")
	}
}
func TestHealth(t *testing.T) {
	c := New("")
	watch(t, c, 1)
	for _, sec := range []int{1, 15, 30, 45} {
		s := frame(sec, "online", "busy")
		count := uint64(2)
		if sec >= 15 {
			count++
		}
		s.Nodes[0].GPUs[1].ECC = &count
		c.Observe(s)
	}
	for _, sec := range []int{50, 65, 80, 95} {
		s := frame(sec, "online", "busy")
		s.Nodes[0].GPUs = s.Nodes[0].GPUs[:1]
		c.Observe(s)
	}
	v := c.View()
	if v.Unread != 3 || v.Events[0].Kind != "missing" || v.Events[1].Kind != "hot" || v.Events[2].Kind != "ecc" {
		t.Fatal(v)
	}
	c.Change("read", Card{}, 0, model.Snapshot{})
	if c.View().Unread != 0 || len(c.View().Events) != 3 || c.View().Available {
		t.Fatal("inbox or demo")
	}
}

func TestWatchBeforeFirstFreeSample(t *testing.T) {
	c := New("")
	watch(t, c, 0)
	c.Observe(frame(1, "online", "free"))
	c.Observe(frame(11, "online", "free"))
	if c.View().Unread != 1 {
		t.Fatal(c.View())
	}
	c.Change("remove", Card{Node: "demo"}, 0, model.Snapshot{})
	c.Observe(frame(20, "stale", ""))
	c.Observe(frame(40, "stale", ""))
	if c.View().Unread != 1 || len(c.View().Cards) > 0 {
		t.Fatal(c.View())
	}
}
func TestECCBurst(t *testing.T) {
	c := New("")
	watch(t, c, 0)
	for i := 1; i <= 310; i++ {
		s := frame(i, "online", "busy")
		count := uint64(i)
		s.Nodes[0].GPUs[0].ECC = &count
		c.Observe(s)
	}
	if c.View().Unread != 2 {
		t.Fatal(c.View())
	}
}

func TestDeliveryWithoutBrowser(t *testing.T) {
	c := New("")
	c.state.Available = true
	c.state.Desktop = true
	watch(t, c, 0)
	watch(t, c, 1)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	sent := make(chan string, 1)
	go c.Run(ctx, func(_ context.Context, text string) bool { sent <- text; return true })
	c.Observe(frame(1, "online", "free"))
	c.Observe(frame(11, "online", "free"))
	select {
	case text := <-sent:
		if !strings.Contains(text, "共 2 条") || len(c.View().Events) != 2 {
			t.Fatal(text)
		}
	case <-ctx.Done():
		t.Fatal("no desktop delivery")
	}
}
func TestIgnoreUnsubscribedHostAndManualStops(t *testing.T) {
	c := New("")
	watch(t, c, 0)
	for i := 1; i <= 50; i++ {
		s := frame(i, "disconnected", "")
		other := frame(i, "online", "busy").Nodes[0]
		other.ID = "other"
		if i > 10 {
			other.Online = false
			other.Status = "unreachable"
		}
		s.Nodes = append(s.Nodes, other)
		c.Observe(s)
	}
	if len(c.View().Events) != 0 {
		t.Fatal(c.View())
	}
}
