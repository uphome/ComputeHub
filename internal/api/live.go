package api

import (
	"computehub/internal/alerts"
	"computehub/internal/connection"
	"computehub/internal/model"
	"computehub/internal/service"
	"computehub/internal/store"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"mime"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// Full snapshots require a browser session. Management also needs desktop approval.
// The local OS account/machine is trusted. No CORS support.
func Dashboard(h *store.History, live *service.Live, addr string, commands chan<- string, inbox *alerts.Center) http.Handler {
	return liveHandler(h, live, addr, confirmManagement, commands, inbox)
}
func liveHandler(h *store.History, live *service.Live, addr string, confirm func(string) bool, commands chan<- string, centers ...*alerts.Center) http.Handler {
	var inbox *alerts.Center
	if len(centers) > 0 {
		inbox = centers[0]
	}
	initial, _ := h.Watch()
	mock := initial.Mock
	if mock && inbox != nil && !inbox.Demo() {
		inbox = alerts.New("")
	}
	instance := rand.Text()
	var stopping atomic.Bool
	view := New(h)
	admin := rand.Text()
	adminCookie := "ch_admin_" + strings.TrimPrefix(addr, "127.0.0.1:")
	var pending atomic.Bool
	token := rand.Text()
	cookie := "ch_session_" + strings.TrimPrefix(addr, "127.0.0.1:")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		origin := r.Header.Get("Origin")
		site := r.Header.Get("Sec-Fetch-Site")
		if r.Host != addr || (origin != "" && origin != "http://"+addr) || (r.URL.Path != "/" && site != "" && site != "none" && site != "same-origin") {
			http.Error(w, "Use http://"+addr+"/", 403)
			return
		}
		if r.Method == "HEAD" && r.URL.Path == "/" {
			w.Header().Set("X-ComputeHub-Instance", instance)
		}
		// Demo notifications are in-memory only and never reach the desktop.
		if mock && r.URL.Path != "/api/alerts" && r.URL.Path != "/manage/alerts" && r.URL.Path != "/manage/unlock" && r.URL.Path != "/manage/service" {
			view.ServeHTTP(w, r)
			return
		}
		// The MCP client only has a GET operation, no cookies or management capability.
		if r.URL.Path == "/read/overview" {
			if r.Method != "GET" || origin != "" || site != "" || r.Header.Get("X-ComputeHub") != "read" {
				http.Error(w, "forbidden", 403)
				return
			}
			result, err := service.OverviewFrom(h.Recent(300), time.Now())
			if err != nil {
				http.Error(w, "cache unavailable", 503)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(result)
			return
		}
		if r.URL.Path == "/" && r.Method == "GET" {
			http.SetCookie(w, &http.Cookie{Name: cookie, Value: token, Path: "/api/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		}
		if !mock && strings.HasPrefix(r.URL.Path, "/api/") {
			c, err := r.Cookie(cookie)
			if err != nil || subtle.ConstantTimeCompare([]byte(c.Value), []byte(token)) != 1 {
				http.Error(w, "Reload dashboard", 403)
				return
			}
		}
		if r.URL.Path == "/api/alerts" && inbox != nil {
			if r.Method != "GET" {
				http.Error(w, "GET only", 405)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(inbox.View())
			return
		}
		if r.URL.Path == "/api/mcp-config" {
			if r.Method != "GET" {
				http.Error(w, "GET only", 405)
				return
			}
			path, err := os.Executable()
			if err != nil {
				http.Error(w, "Cannot resolve executable", 500)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"command": path})
			return
		}
		if r.URL.Path != "/manage/alerts" && r.URL.Path != "/manage/servers" && r.URL.Path != "/manage/unlock" && r.URL.Path != "/manage/service" {
			view.ServeHTTP(w, r)
			return
		}
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if r.Method != "POST" || origin != "http://"+addr || r.Header.Get("X-ComputeHub") != "manage" || media != "application/x-www-form-urlencoded" {
			http.Error(w, "forbidden", 403)
			return
		}
		c, err := r.Cookie(adminCookie)
		allowed := err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(admin)) == 1
		if r.URL.Path == "/manage/unlock" {
			if !allowed {
				code := r.Header.Get("X-Confirmation")
				if len(code) != 6 || strings.Trim(code, "0123456789") != "" || !pending.CompareAndSwap(false, true) {
					http.Error(w, "forbidden", 403)
					return
				}
				defer pending.Store(false)
				start := time.Now()
				if !confirm(code) || time.Since(start) > 2*time.Minute || r.Context().Err() != nil {
					http.Error(w, "denied", 403)
					return
				}
				http.SetCookie(w, &http.Cookie{Name: adminCookie, Value: admin, Path: "/manage/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path == "/manage/alerts" && (allowed || mock) {
			if inbox == nil || stopping.Load() {
				http.Error(w, "unavailable", 503)
				return
			}
			manageAlerts(w, r, h, inbox)
			return
		}
		if !allowed {
			http.Error(w, "management approval required", 403)
			return
		}
		if r.URL.Path == "/manage/service" {
			manageService(w, r, commands, &stopping, instance)
			return
		}
		if stopping.Load() || live == nil {
			http.Error(w, "unavailable", 503)
			return
		}
		manageServers(w, r, live, inbox)
	})
}
func manageServers(w http.ResponseWriter, r *http.Request, live *service.Live, inbox *alerts.Center) {
	http.NewResponseController(w).SetReadDeadline(time.Now().Add(5 * time.Second))
	r.Body = http.MaxBytesReader(w, r.Body, 32768)
	if r.ParseForm() != nil {
		http.Error(w, "invalid form", 400)
		return
	}
	f := r.PostForm
	id := f.Get("id")
	var problem string
	var options []connection.Profile
	switch f.Get("action") {
	case "discover", "import":
		ps, err := connection.Discover(r.Context())
		if err != nil {
			problem = "config"
			break
		}
		if f.Get("action") == "discover" {
			options = ps
			break
		}
		selected := []connection.Profile{}
		for _, name := range f["selected"] {
			for _, p := range ps {
				if p.ID == name {
					selected = append(selected, p)
					break
				}
			}
		}
		if len(selected) == 0 || len(selected) != len(f["selected"]) {
			problem = "invalid"
			break
		}
		problem = live.Update(selected, "")
	case "add":
		port, _ := strconv.Atoi(f.Get("port"))
		p := connection.Profile{ID: id, Host: f.Get("host"), User: f.Get("user"), Port: port}
		problem = live.Update([]connection.Profile{p}, "")
	case "remove":
		if id == "" {
			problem = "invalid"
		} else {
			problem = live.Update(nil, id)
			if problem == "" && inbox != nil {
				problem = inbox.Change("remove", alerts.Card{Node: id}, 0, model.Snapshot{})
			}
		}
	case "disconnect":
		live.Disconnect(id)
	case "forget", "forget_all":
		all := f.Get("action") == "forget_all"
		if all != (id == "") {
			problem = "invalid"
			break
		}
		problem = live.Forget(id)
	case "connect":
		problem = live.Login(id, f.Get("user"), f.Get("password"), service.LoginOptions{
			Method: f.Get("method"), Save: f.Get("save"), Auto: f.Get("auto") == "on", NoRetry: f.Get("retry") == "off",
		})
	default:
		problem = "invalid"
	}
	w.Header().Set("Content-Type", "application/json")
	if problem != "" {
		w.WriteHeader(400)
	}
	json.NewEncoder(w).Encode(map[string]any{"error": problem, "options": options})
}
