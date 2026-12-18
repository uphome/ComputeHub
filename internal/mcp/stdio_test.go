package mcp

import (
	"bufio"
	"bytes"
	"computehub/internal/service"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestProtocol(t *testing.T) {
	input := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-11-25"}}
{"jsonrpc":"2.0","method":"notifications/initialized"}
{"jsonrpc":"2.0","id":2,"method":"tools/list"}
{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"disconnect"}}
{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"cluster_overview","arguments":{"command":"invalid"}}}
{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"cluster_overview","arguments":{}}}
{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"cluster_overview"}}
`
	var b bytes.Buffer
	calls := 0
	err := Serve(strings.NewReader(input), &b, func() (service.Overview, error) {
		calls++
		if calls > 1 {
			return service.Overview{}, unavailable
		}
		return service.Overview{At: 41}, nil
	})
	if err != nil || calls != 2 {
		t.Fatal(calls, err)
	}
	scanner := bufio.NewScanner(&b)
	for _, want := range []string{"ComputeHub", "readOnlyHint", "-32602", "-32602", "41", "isError"} {
		if !scanner.Scan() || !strings.Contains(scanner.Text(), want) {
			t.Fatal(want, scanner.Text())
		}
	}
	if scanner.Scan() {
		t.Fatal("extra response")
	}
}
func TestRead(t *testing.T) {
	for _, mode := range []string{"live", "mock", "old", "redirect"} {
		t.Run(mode, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/read/overview" || r.Method != "GET" || r.Header.Get("X-ComputeHub") != "read" || len(r.Cookies()) != 0 {
					t.Error("unexpected access")
				}
				if mode == "redirect" {
					http.Redirect(w, r, "/manage/servers", 302)
					return
				}
				o := service.Overview{At: time.Now().UnixMilli(), Nodes: []service.NodeView{}, Mock: mode == "mock"}
				if mode == "old" {
					o.At -= 20000
				}
				json.NewEncoder(w).Encode(o)
			}))
			defer srv.Close()
			if _, err := Read(srv.Listener.Addr().String()); (mode == "live") != (err == nil) {
				t.Fatal(mode, err)
			}
		})
	}
}
