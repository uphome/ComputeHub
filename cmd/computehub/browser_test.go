package main

import (
	"computehub/internal/api"
	"computehub/internal/model"
	"computehub/internal/store"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDetectDashboard(t *testing.T) {
	for _, mock := range []bool{false, true} {
		h := store.New(1)
		h.Add(model.Snapshot{Mock: mock})
		server := httptest.NewServer(api.New(h))
		addr := server.Listener.Addr().String()
		if !running(addr, mock) || running(addr, !mock) {
			t.Fatal("mode mismatch", mock)
		}
		server.Close()
	}
}
func TestRejectOtherService(t *testing.T) {
	h := store.New(1)
	h.Add(model.Snapshot{})
	target := httptest.NewServer(api.New(h))
	defer target.Close()
	for _, code := range []int{200, 302} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if code == 302 {
				http.Redirect(w, r, target.URL, code)
				return
			}
			w.WriteHeader(code)
		}))
		if running(s.Listener.Addr().String(), false) {
			t.Fatal("accepted foreign service", code)
		}
		s.Close()
	}
}
