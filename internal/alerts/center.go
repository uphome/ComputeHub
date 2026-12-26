// Package alerts watches prepared samples. It never opens a connection.
package alerts

import (
	"computehub/internal/model"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

type Card struct {
	Node string `json:"node"`
	GPU  int    `json:"gpu"`
}
type Config struct {
	Cards   []Card `json:"cards"`
	Desktop bool   `json:"desktop"`
	Limit   int    `json:"limit"`
}
type Event struct {
	Card
	At   int64  `json:"at"`
	Kind string `json:"kind"`
	Text string `json:"text"`
}
type View struct {
	Config
	Mock      bool    `json:"mock"`
	Revision  uint64  `json:"revision"`
	Events    []Event `json:"events"`
	Unread    int     `json:"unread"`
	Available bool    `json:"available"`
	Warning   string  `json:"warning,omitempty"`
}
type tracker struct {
	last                              int64
	armed                             bool
	freeSince, hotSince, missingSince int64
	hot, missing                      bool
	ecc                               *uint64
	lastECC                           int64
}
type link struct {
	online bool
	lost   int64
}
type Center struct {
	changes  sync.Mutex
	mu       sync.Mutex
	path     string
	state    View
	tracks   map[Card]*tracker
	links    map[string]*link
	send     chan string
	lastTest time.Time
}

// A pathless center is an isolated demo. Disk and desktop operations stay off
// the sampling path, even when Windows is slow or notifications are blocked.
func New(path string) *Center {
	c := &Center{path: path, tracks: map[Card]*tracker{}, links: map[string]*link{}, send: make(chan string, 32)}
	c.state = View{Mock: path == "", Config: Config{Cards: []Card{}, Desktop: path != "" && supported, Limit: 85}, Revision: 1, Events: []Event{}, Available: path != "" && supported}
	if path != "" {
		b, err := os.ReadFile(path)
		var cfg Config
		if err == nil && json.Unmarshal(b, &cfg) == nil && cfg.Limit >= 50 && cfg.Limit <= 110 && len(cfg.Cards) <= 512 {
			c.state.Config = cfg
		} else if !errors.Is(err, os.ErrNotExist) {
			c.state.Warning = "订阅配置无法读取，请检查 alerts.json"
		}
	}
	return c
}
func (c *Center) Demo() bool { return c.path == "" }

func (c *Center) View() View {
	c.mu.Lock()
	defer c.mu.Unlock()
	v := c.state
	v.Cards = append([]Card{}, v.Cards...)
	v.Events = append([]Event{}, v.Events...)
	return v
}
func (c *Center) save(cfg Config) error {
	if c.path == "" {
		return nil
	}
	dir := filepath.Dir(c.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".alerts-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(cfg)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), c.path)
}
func findGPU(n model.Node, index int) *model.GPU {
	for i := range n.GPUs {
		if n.GPUs[i].Index == index {
			return &n.GPUs[i]
		}
	}
	return nil
}
func (c *Center) Change(action string, k Card, value int, s model.Snapshot) string {
	c.changes.Lock()
	defer c.changes.Unlock()
	cfg := c.View().Config
	var initial model.Node
	switch action {
	case "watch":
		if slices.Contains(cfg.Cards, k) {
			return ""
		}
		if len(cfg.Cards) >= 512 {
			return "limit"
		}
		ok := false
		for _, n := range s.Nodes {
			if n.ID == k.Node && n.Online && findGPU(n, k.GPU) != nil {
				initial = n
				ok = true
				break
			}
		}
		if !ok {
			return "unavailable"
		}
		cfg.Cards = append(cfg.Cards, k)
	case "unwatch", "remove":
		previous := len(cfg.Cards)
		cfg.Cards = slices.DeleteFunc(cfg.Cards, func(item Card) bool { return item.Node == k.Node && (action == "remove" || item == k) })
		if previous == len(cfg.Cards) {
			return ""
		}
	case "desktop":
		if c.Demo() || !supported || (value != 0 && value != 1) {
			return "invalid"
		}
		cfg.Desktop = value == 1
	case "limit":
		if value < 50 || value > 110 {
			return "invalid"
		}
		cfg.Limit = value
	case "read", "clear", "test":
		c.mu.Lock()
		defer c.mu.Unlock()
		if action == "test" {
			if time.Since(c.lastTest) < 5*time.Second {
				return "wait"
			}
			if c.path != "" && !c.state.Available {
				return "invalid"
			}
			c.lastTest = time.Now()
			c.record(Event{Card: Card{GPU: -1}, Kind: "test", At: time.Now().UnixMilli(), Text: "测试通知 · ComputeHub 正在运行"})
			return ""
		} else {
			c.state.Unread = 0
			if action == "clear" {
				c.state.Events = []Event{}
			}
		}
		c.state.Revision++
		return ""
	default:
		return "invalid"
	}
	if c.save(cfg) != nil {
		return "save_failed"
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, t := range c.tracks {
		if !slices.Contains(cfg.Cards, key) {
			delete(c.tracks, key)
		}
		if c.state.Limit != cfg.Limit {
			t.hotSince = 0
			t.hot = false
		}
	}
	for id := range c.links {
		if !slices.ContainsFunc(cfg.Cards, func(k Card) bool { return k.Node == id }) {
			delete(c.links, id)
		}
	}
	c.state.Config = cfg
	if c.state.Warning == "订阅配置无法读取，请检查 alerts.json" {
		c.state.Warning = ""
	}
	if action == "watch" {
		// Seed from the exact sample that was validated at subscription time.
		c.links[k.Node] = &link{online: true}
		c.observeCard(initial, k, s.At)
	}
	c.state.Revision++
	return ""
}

// Called with mu held. Keep a bounded in-memory inbox, independent of delivery.
func (c *Center) record(e Event) {
	c.state.Events = append([]Event{e}, c.state.Events[:min(49, len(c.state.Events))]...)
	c.state.Unread = min(c.state.Unread+1, 50)
	c.state.Revision++
	if c.state.Available && (c.state.Desktop || e.Kind == "test") {
		select {
		case c.send <- e.Text:
		default:
			c.state.Warning = "系统通知繁忙，详情已保留在通知记录"
		}
	}
}

func (c *Center) observeCard(n model.Node, k Card, at int64) {
	t := c.tracks[k]
	if t == nil {
		t = &tracker{}
		c.tracks[k] = t
	}
	sample := n.SampledAt
	if sample == 0 {
		sample = at
	} // demo
	if sample <= t.last {
		return
	}
	t.last = sample
	emit := func(kind, detail string) {
		c.record(Event{Card: k, At: at, Kind: kind, Text: fmt.Sprintf("%s · GPU %d %s", k.Node, k.GPU, detail)})
	}
	g := findGPU(n, k.GPU)
	if g == nil || g.State == "unknown" {
		t.armed = false
		t.freeSince, t.hotSince = 0, 0
		t.ecc = nil
		if t.missingSince == 0 {
			t.missingSince = sample
		}
		if !t.missing && sample-t.missingSince >= 30000 {
			emit("missing", "连续 30 秒未获得有效读数")
			t.missing = true
		}
		return
	}
	t.missingSince, t.missing = 0, false
	if g.Temperature >= c.state.Limit {
		if t.hotSince == 0 {
			t.hotSince = sample
		}
		if !t.hot && sample-t.hotSince >= 30000 {
			emit("hot", fmt.Sprintf("持续高温 · %d °C", g.Temperature))
			t.hot = true
		}
	} else {
		t.hotSince = 0
		if g.Temperature > 0 && g.Temperature <= c.state.Limit-3 {
			t.hot = false
		}
	}
	if g.ECC != nil {
		if t.ecc != nil && *g.ECC > *t.ecc && (t.lastECC == 0 || sample-t.lastECC >= 300000) {
			t.lastECC = sample
			emit("ecc", "新增不可纠正的 ECC 错误")
		}
		t.ecc = g.ECC
	}
	if g.State != "free" {
		t.armed = true
		t.freeSince = 0
	} else if t.armed {
		if t.freeSince == 0 {
			t.freeSince = sample
		}
		if sample-t.freeSince >= 10000 {
			emit("free", "已空闲")
			t.armed = false
		}
	}
}

// Observe consumes a single immutable frame. One outage per server, regardless
// of subscription count. Manual stops and startup failures never arm an outage.
func (c *Center) Observe(s model.Snapshot) uint64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	byNode := map[string][]Card{}
	for _, k := range c.state.Cards {
		byNode[k.Node] = append(byNode[k.Node], k)
	}
	for _, n := range s.Nodes {
		cards := byNode[n.ID]
		if len(cards) == 0 {
			continue
		}
		l := c.links[n.ID]
		if l == nil {
			l = &link{}
			c.links[n.ID] = l
		}
		if n.Online {
			l.online, l.lost = true, 0
			for _, k := range cards {
				c.observeCard(n, k, s.At)
			}
			continue
		}
		for _, k := range cards {
			delete(c.tracks, k)
		}
		if n.Status == "disconnected" || n.Status == "connecting" || n.Status == "" {
			*l = link{}
			continue
		}
		if !l.online {
			continue
		}
		if l.lost == 0 {
			l.lost = s.At
		}
		if s.At-l.lost >= 15000 {
			c.record(Event{Card: Card{Node: n.ID, GPU: -1}, At: s.At, Kind: "offline", Text: n.ID + " · 监控连接中断超过 15 秒"})
			l.online = false
		}
	}
	return c.state.Revision
}
