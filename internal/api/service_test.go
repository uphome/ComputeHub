package api

import (
	"computehub/internal/model"
	"computehub/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServiceControl(t *testing.T) {
	for _, mock := range []bool{false, true} {
		for _, action := range []string{"restart", "stop"} {
			h := store.New(1)
			h.Add(model.Snapshot{Mock: mock})
			commands := make(chan string, 2)
			handler := liveHandler(h, nil, local, func(s string) bool { return s == "123456" }, commands)
			post := func(path, form, origin, scope string, c *http.Cookie) *httptest.ResponseRecorder {
				req := httptest.NewRequest("POST", "http://"+local+path, strings.NewReader(form))
				req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				req.Header.Set("X-ComputeHub", scope)
				req.Header.Set("Origin", origin)
				if c != nil {
					req.AddCookie(c)
				}
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, req)
				return w
			}
			home := httptest.NewRecorder()
			handler.ServeHTTP(home, httptest.NewRequest("GET", "http://"+local+"/", nil))
			var read *http.Cookie
			if !mock {
				read = home.Result().Cookies()[0]
			}
			admin := grant(t, handler)
			const path = "/manage/service"
			const origin = "http://" + local
			valid := "action=" + action
			if post(path, valid, origin, "manage", read).Code != 403 || post(path, valid, "http://example.org", "manage", admin).Code != 403 || post(path, valid, origin, "read", admin).Code != 403 {
				t.Fatal("management boundary")
			}
			for _, invalid := range []string{"action=other", "action=stop&action=restart", "action=stop&port=1234", "action=restart&args=--try-keys", "action=" + strings.Repeat("x", 200)} {
				if post(path, invalid, origin, "manage", admin).Code != 400 {
					t.Fatal("invalid request accepted")
				}
			}
			if mock && post("/manage/servers", "action=discover", origin, "manage", admin).Code != 405 {
				t.Fatal("mock exposes connection management")
			}
			if len(commands) != 0 {
				t.Fatal("unexpected command")
			}
			accepted := post(path, valid, origin, "manage", admin)
			if accepted.Code != 202 || len(commands) != 1 || <-commands != action {
				t.Fatal("not accepted")
			}
			head := httptest.NewRecorder()
			handler.ServeHTTP(head, httptest.NewRequest("HEAD", origin+"/", nil))
			instance := head.Header().Get("X-ComputeHub-Instance")
			if instance == "" || instance != accepted.Header().Get("X-ComputeHub-Instance") {
				t.Fatal("missing instance")
			}
			if post(path, valid, origin, "manage", admin).Code != 409 || len(commands) != 0 {
				t.Fatal("duplicate action")
			}
		}
	}
}
