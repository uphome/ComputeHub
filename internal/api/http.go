package api

import (
	"computehub/internal/store"
	"computehub/web"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func New(h *store.History) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(web.Assets))
	mux.HandleFunc("GET /api/cluster", func(w http.ResponseWriter, r *http.Request) {
		s, _ := h.Watch()
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s)
	})
	mux.HandleFunc("GET /api/history", func(w http.ResponseWriter, r *http.Request) {
		limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
		if r.URL.Query().Get("limit") == "" {
			limit = 120
			err = nil
		}
		if err != nil || limit < 1 || limit > 300 {
			http.Error(w, "limit must be 1..300", 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(h.Recent(limit))
	})
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		controller := http.NewResponseController(w)
		for {
			s, next := h.Watch()
			controller.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if _, err := w.Write([]byte("data: ")); err != nil {
				return
			}
			if err := json.NewEncoder(w).Encode(s); err != nil {
				return
			}
			if _, err := w.Write([]byte("\n")); err != nil || controller.Flush() != nil {
				return
			}
			select {
			case <-r.Context().Done():
				return
			case <-next:
			}
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" && r.Method == "HEAD" {
			current, _ := h.Watch()
			mode := "live"
			if current.Mock {
				mode = "mock"
			}
			w.Header().Set("X-ComputeHub-Dashboard", mode)
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; object-src 'none'; base-uri 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}
