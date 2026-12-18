package api

import (
	"bufio"
	"computehub/internal/model"
	"computehub/internal/store"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReadOnly(t *testing.T) {
	h := store.New(5)
	h.Add(model.Snapshot{Mock: true, At: 4})
	router := New(h)
	for _, tc := range []struct {
		method, url string
		code        int
		body        string
	}{
		{"GET", "/api/cluster", 200, `"mock":true`}, {"GET", "/api/history?limit=1", 200, `[{"at":4`},
		{"GET", "/api/history?limit=0", 400, "limit"}, {"GET", "/api/history?limit=301", 400, "limit"},
		{"POST", "/api/cluster", 405, ""}, {"GET", "/", 200, "ComputeHub"}, {"GET", "/js/app.js", 200, "EventSource"},
		{"GET", "/go.mod", 404, ""},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(tc.method, tc.url, nil))
		if w.Code != tc.code || !strings.Contains(w.Body.String(), tc.body) {
			t.Errorf("%s %s returned %d", tc.method, tc.url, w.Code)
		}
	}
}
func TestEventStream(t *testing.T) {
	h := store.New(3)
	h.Add(model.Snapshot{Mock: true, At: 1})
	srv := httptest.NewServer(New(h))
	defer srv.Close()
	client := srv.Client()
	client.Timeout = 3 * time.Second
	resp, err := client.Get(srv.URL + "/api/events")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatal(resp.Header)
	}
	scan := bufio.NewScanner(resp.Body)
	for i := int64(1); i <= 2; i++ {
		var s model.Snapshot
		if !scan.Scan() || !strings.HasPrefix(scan.Text(), "data: ") || json.Unmarshal([]byte(strings.TrimPrefix(scan.Text(), "data: ")), &s) != nil || !s.Mock || s.At != i || !scan.Scan() || scan.Text() != "" {
			t.Fatalf("invalid event %d: %v", i, scan.Err())
		}
		h.Add(model.Snapshot{Mock: true, At: i + 1})
	}
}
