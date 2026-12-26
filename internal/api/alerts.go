package api

import (
	"computehub/internal/alerts"
	"computehub/internal/store"
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

func manageAlerts(w http.ResponseWriter, r *http.Request, h *store.History, inbox *alerts.Center) {
	http.NewResponseController(w).SetReadDeadline(time.Now().Add(5 * time.Second))
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if r.ParseForm() != nil {
		http.Error(w, "invalid form", 400)
		return
	}
	f := r.PostForm
	action := f.Get("action")
	k := alerts.Card{Node: f.Get("node")}
	var err error
	value := 0
	switch action {
	case "watch", "unwatch":
		k.GPU, err = strconv.Atoi(f.Get("gpu"))
		if err != nil || k.GPU < 0 || k.GPU > 1023 || k.Node == "" {
			action = ""
		}
	case "limit", "desktop":
		value, err = strconv.Atoi(f.Get("value"))
		if err != nil {
			action = ""
		}
	case "read", "clear", "test":
	default:
		action = ""
	}
	s, _ := h.Watch()
	problem := inbox.Change(action, k, value, s)
	w.Header().Set("Content-Type", "application/json")
	if problem != "" {
		w.WriteHeader(400)
	}
	json.NewEncoder(w).Encode(map[string]any{"mock": inbox.Demo(), "error": problem, "view": inbox.View()})
}
