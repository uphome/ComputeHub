package api

import (
	"bufio"
	"computehub/internal/connection"
	"computehub/internal/mcp"
	"computehub/internal/model"
	"computehub/internal/service"
	"computehub/internal/store"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const local = "127.0.0.1:8730"

func grant(t *testing.T, handler http.Handler) *http.Cookie {
	t.Helper()
	req := httptest.NewRequest("POST", "http://"+local+"/manage/unlock", nil)
	req.Header.Set("X-Confirmation", "123456")
	req.Header.Set("X-ComputeHub", "manage")
	req.Header.Set("Origin", "http://"+local)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	if w.Code != 204 || len(w.Result().Cookies()) != 1 {
		t.Fatal("expected desktop confirmation", w.Code)
	}
	return w.Result().Cookies()[0]
}
func TestSplit(t *testing.T) {
	h := store.New(2)
	h.Add(model.Snapshot{At: time.Now().UnixMilli()})
	handler := liveHandler(h, nil, local, func(string) bool { return false }, nil)
	for _, tc := range []struct {
		verb, path, scope string
		code              int
	}{
		{"GET", "/read/overview", "read", 200}, {"POST", "/read/overview", "read", 403}, {"GET", "/read/overview", "", 403},
		{"POST", "/manage/unlock", "manage", 403}, {"POST", "/manage/servers", "read", 403}, {"POST", "/api/servers", "manage", 403},
	} {
		req := httptest.NewRequest(tc.verb, "http://"+local+tc.path, nil)
		req.Header.Set("X-ComputeHub", tc.scope)
		if tc.verb == "POST" {
			req.Header.Set("Origin", "http://"+local)
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.Header.Set("X-Confirmation", "123456")
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.code || len(w.Result().Cookies()) > 0 {
			t.Fatal(tc, w.Code)
		}
	}
}
func TestMCPConfig(t *testing.T) {
	handler := liveHandler(store.New(1), nil, local, func(string) bool { t.Fatal("unexpected management"); return false }, nil)
	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest("GET", "http://"+local+"/", nil))
	for _, tc := range []struct {
		method string
		cookie bool
		status int
	}{
		{"GET", false, 403}, {"POST", true, 405}, {"GET", true, 200},
	} {
		req := httptest.NewRequest(tc.method, "http://"+local+"/api/mcp-config", nil)
		if tc.cookie {
			req.AddCookie(page.Result().Cookies()[0])
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Fatal(tc, w.Code)
		}
		if tc.status == 200 {
			var cfg map[string]string
			exe, err := os.Executable()
			if err != nil || json.Unmarshal(w.Body.Bytes(), &cfg) != nil || len(cfg) != 1 || cfg["command"] != exe {
				t.Fatal("unexpected config")
			}
		}
	}
}
func TestManagement(t *testing.T) {
	path := filepath.Join(t.TempDir(), "servers.json")
	live, err := service.NewLive(path)
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	handler := liveHandler(store.New(2), live, local, func(s string) bool { return s == "123456" }, nil)
	call := func(method, route, origin string, c *http.Cookie, body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "http://"+local+route, strings.NewReader(body))
		if c != nil {
			r.AddCookie(c)
		}
		r.Header.Set("Origin", origin)
		r.Header.Set("X-ComputeHub", "manage")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		return w
	}
	c := call("GET", "/", "", nil, "").Result().Cookies()[0]
	if call("GET", "/api/cluster", "", nil, "").Code != 403 {
		t.Fatal("missing session accepted")
	}
	if call("POST", "/manage/servers", "http://example.com", c, "action=remove").Code != 403 {
		t.Fatal("cross site accepted")
	}
	if call("POST", "/manage/servers", "http://"+local, c, "action=add").Code != 403 {
		t.Fatal("read cookie used for management")
	}
	if call("POST", "/manage/servers", "http://"+local, c, "action=forget_all").Code != 403 {
		t.Fatal("read cookie can clear passwords")
	}
	c = grant(t, handler)
	for _, body := range []string{"action=forget", "action=forget_all&id=test", "action=connect&id=test&method=saved"} {
		if call("POST", "/manage/servers", "http://"+local, c, body).Code != 400 {
			t.Fatal("invalid credential action accepted")
		}
	}
	if call("POST", "/manage/servers", "http://"+local, c, "action=forget_all").Code != 200 {
		t.Fatal("clear empty list")
	}
	r := call("POST", "/manage/servers", "http://"+local, c, "action=add&id=test&host=localhost&port=22&user=test&password=fixture")
	if r.Code != 200 {
		t.Fatal(r.Body.String())
	}
	b, err := os.ReadFile(path)
	if err != nil || strings.Contains(string(b), "fixture") || strings.Contains(string(b), "password") {
		t.Fatal("bad profile")
	}
	if call("POST", "/manage/servers", "http://"+local, c, "action=remove&id=test").Code != 200 || len(live.Profiles()) != 0 {
		t.Fatal("remove failed")
	}
}

// A private loopback SSH server with a synthetic GPU. Never use the user's known_hosts.
func TestSSHLoginAndStreaming(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	dir := filepath.Join(home, ".ssh")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	addr := listener.Addr().String()
	key := func() ssh.Signer {
		_, k, e := ed25519.GenerateKey(rand.Reader)
		if e != nil {
			t.Fatal(e)
		}
		signer, e := ssh.NewSignerFromKey(k)
		if e != nil {
			t.Fatal(e)
		}
		return signer
	}
	signer := key()
	cfg := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, b []byte) (*ssh.Permissions, error) {
		if c.User() == "tester" && string(b) == "test-only" {
			return nil, nil
		}
		return nil, fmt.Errorf("denied")
	}}
	cfg.AddHostKey(signer)
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 4; i++ {
			raw, e := listener.Accept()
			if e != nil {
				done <- e
				return
			}
			raw.SetDeadline(time.Now().Add(12 * time.Second))
			c, chans, reqs, e := ssh.NewServerConn(raw, cfg)
			if e != nil {
				raw.Close()
				continue
			}
			defer c.Close()
			go ssh.DiscardRequests(reqs)
			ch := <-chans
			if ch == nil || ch.ChannelType() != "session" {
				done <- fmt.Errorf("session expected")
				return
			}
			stream, requests, e := ch.Accept()
			if e != nil {
				done <- e
				return
			}
			r := <-requests
			var payload struct{ Command string }
			if r == nil || r.Type != "exec" || ssh.Unmarshal(r.Payload, &payload) != nil || !strings.HasPrefix(payload.Command, "exec python3 -I -B -S") {
				done <- fmt.Errorf("unexpected command")
				return
			}
			r.Reply(true, nil)
			var size int
			_, e = fmt.Sscanf(strings.Split(payload.Command, "read(")[1], "%d", &size)
			if e != nil || size < 1 {
				done <- fmt.Errorf("missing probe length")
				return
			}
			if _, e = io.CopyN(io.Discard, stream, int64(size)); e != nil {
				done <- e
				return
			}
			fmt.Fprintln(stream, "1")
			scan := bufio.NewReader(stream)
			for j := 0; j < 2; j++ {
				if b, e := scan.ReadByte(); e != nil || b != '?' {
					done <- fmt.Errorf("heartbeat missing")
					return
				}
				probe := ""
				if j == 0 {
					probe = `"probe":{"seconds":301,"samples":101,"done":true,"peakKiB":20480,"meanMs":1.2,"cpuPct":0.2},`
				}
				fmt.Fprintln(stream, "{"+probe+`"source":"nvml","cpu":10,"ram":20,"gpus":[{"name":"test","index":0,"util":0,"usedMiB":0,"totalMiB":4096,"processes":[]}]}`)
				if i == 2 {
					// Drop the first healthy transport without sending an exit status.
					c.Close()
					break
				}
			}
			if i == 2 {
				continue
			}
			if _, e = scan.ReadByte(); e == nil {
				done <- fmt.Errorf("connection still open")
				return
			}
			done <- nil
			return
		}
		done <- fmt.Errorf("test server exhausted")
	}()
	l, err := service.NewLive(filepath.Join(home, "servers.json"))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	p := connection.Profile{ID: "sample", Host: "127.0.0.1", Port: listener.Addr().(*net.TCPAddr).Port, User: "tester"}
	if code := l.Update([]connection.Profile{p}, ""); code != "" {
		t.Fatal(code)
	}
	handler := liveHandler(store.New(2), l, local, func(s string) bool { return s == "123456" }, nil)
	landing := httptest.NewRecorder()
	handler.ServeHTTP(landing, httptest.NewRequest("GET", "http://"+local+"/", nil))
	cookie := grant(t, handler)
	for i, expected := range []string{"host_key", "auth_required", "online"} {
		k := signer
		if i == 0 {
			k = key()
		}
		line := knownhosts.Line([]string{addr}, k.PublicKey())
		if e := os.WriteFile(filepath.Join(dir, "known_hosts"), []byte(line+"\n"), 0600); e != nil {
			t.Fatal(e)
		}
		pass := "test-only"
		if i == 1 {
			pass = "wrong"
		}
		fields := url.Values{"action": {"connect"}, "method": {"password"}, "id": {"sample"}, "user": {"tester"}, "password": {pass}}
		req := httptest.NewRequest("POST", "http://"+local+"/manage/servers", strings.NewReader(fields.Encode()))
		req.Header.Set("Origin", "http://"+local)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded;charset=UTF-8")
		req.Header.Set("X-ComputeHub", "manage")
		req.AddCookie(cookie)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatal(w.Body.String())
		}
		deadline := time.Now().Add(17 * time.Second)
		for {
			n := l.Sample(time.Now()).Nodes[0]
			if n.Status == expected && (i < 2 || n.Reconnect != nil && n.Reconnect.Attempts == 1 && n.Reconnect.RecoveredAt > 0 && n.GPUs[0].Seconds >= 2) {
				break
			}
			if time.Now().After(deadline) || (n.Status != "connecting" && n.Status != expected && !(i == 2 && (n.Status == "retry_wait" || n.Status == "reconnecting"))) {
				t.Fatalf("want %s, got %s", expected, n.Status)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	node := l.Sample(time.Now()).Nodes[0]
	if p := node.Probe; p == nil || !p.Done || p.Samples != 101 || p.Peak != 20480 {
		t.Fatal("final probe data lost", p)
	}
	cache := store.New(5)
	cache.Add(service.Prepare(l.Sample(time.Now())))
	viewer := httptest.NewUnstartedServer(nil)
	viewAddr := viewer.Listener.Addr().String()
	viewer.Config.Handler = liveHandler(cache, l, viewAddr, func(string) bool { t.Error("MCP requested management"); return false }, nil)
	viewer.Start()
	defer viewer.Close()
	for range 3 {
		result, err := mcp.Read(viewAddr)
		if err != nil || result.Summary.Free != 1 || result.Nodes[0].GPUs[0].Window.Samples != 1 {
			t.Fatal(err, result)
		}
	}
	sample, _ := json.Marshal(l.Sample(time.Now()))
	if strings.Contains(string(sample), "test-only") {
		t.Fatal("password in snapshot")
	}
	l.Disconnect("sample")
	select {
	case e := <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("disconnect timeout")
	}
}
