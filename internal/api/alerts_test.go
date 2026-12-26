package api

import (
	"computehub/internal/alerts"
	"computehub/internal/model"
	"computehub/internal/store"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAlertAccess(t *testing.T) {
	h := store.New(1)
	snapshot := model.Snapshot{At: 1, Nodes: []model.Node{{ID: "demo", Online: true, GPUs: []model.GPU{{Index: 1, State: "busy"}}}}}
	h.Add(snapshot)
	c := alerts.New(filepath.Join(t.TempDir(), "alerts.json"))
	handler := liveHandler(h, nil, local, func(string) bool { return true }, nil, c)
	page := httptest.NewRecorder()
	handler.ServeHTTP(page, httptest.NewRequest("GET", "http://"+local+"/", nil))
	session := page.Result().Cookies()[0]
	admin := grant(t, handler)
	origin := "http://" + local
	check := func(path, body, from string, cookie *http.Cookie, code int) {
		t.Helper()
		method := "POST"
		if body == "" {
			method = "GET"
		}
		r := httptest.NewRequest(method, origin+path, strings.NewReader(body))
		r.Header.Set("Origin", from)
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("X-ComputeHub", "manage")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s (%s) got %d, want %d", path, body, w.Code, code)
		}
	}
	const path = "/manage/alerts"
	const watch = "action=watch&node=demo&gpu=1"
	check("/api/alerts", "", origin, nil, 403)
	check("/api/alerts", "", origin, session, 200)
	check("/api/alerts", watch, origin, session, 405)
	check(path, watch, origin, session, 403)
	check(path, watch, "http://example.org", admin, 403)
	check(path, "action=remove&node=demo", origin, admin, 400)
	check(path, "action=watch&node=demo&gpu=0", origin, admin, 400)
	check(path, "action=limit&value=1", origin, admin, 400)
	check(path, watch, origin, admin, 200)
	if len(c.View().Cards) != 1 {
		t.Fatal(c.View())
	}
	snapshot.Mock = true
	h.Add(snapshot)
	handler = liveHandler(h, nil, local, nil, nil, c)
	check("/api/alerts", "", origin, nil, 200)
	check(path, "action=limit&value=90", origin, nil, 200)
	check(path, "action=test", "", nil, 403)
	if c.View().Limit != 85 {
		t.Fatal("demo wrote real config")
	}
}
