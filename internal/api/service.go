package api

import (
	"net/http"
	"sync/atomic"
	"time"
)

func manageService(w http.ResponseWriter, r *http.Request, commands chan<- string, stopping *atomic.Bool, instance string) {
	controller := http.NewResponseController(w)
	controller.SetReadDeadline(time.Now().Add(5 * time.Second))
	r.Body = http.MaxBytesReader(w, r.Body, 128)
	if r.URL.RawQuery != "" || r.ParseForm() != nil || len(r.PostForm) != 1 || len(r.PostForm["action"]) != 1 {
		http.Error(w, "invalid request", 400)
		return
	}
	action := r.PostForm.Get("action")
	if action != "stop" && action != "restart" {
		http.Error(w, "invalid action", 400)
		return
	}
	if commands == nil || !stopping.CompareAndSwap(false, true) {
		http.Error(w, "service unavailable", 409)
		return
	}
	// Finish the acknowledgement before main closes the listener and SSE clients.
	w.Header().Set("X-ComputeHub-Instance", instance)
	w.Header().Set("Content-Length", "0")
	w.Header().Set("Connection", "close")
	w.WriteHeader(http.StatusAccepted)
	if controller.Flush() != nil {
		stopping.Store(false)
		return
	}
	commands <- action
}
