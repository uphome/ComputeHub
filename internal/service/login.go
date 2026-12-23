package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"

	"computehub/internal/connection"
	"computehub/internal/model"
)

type vault interface {
	put(string, []byte, string) error
	get(string) ([]byte, error)
	delete(string) error
}

const maxBlob = 2560

var errMissing = errors.New("credential missing")

// Bind a random reference to the exact SSH destination. Never accept vault names from an API.
func target(p connection.Profile) string {
	return fmt.Sprintf("ComputeHub/SSH/v1/%x", sha256.Sum256(fmt.Appendf(nil, "%s/%s/%s/%d/%s/%s", p.Ref, p.ID, p.Host, p.Port, p.User, p.Login)))
}

type LoginOptions struct {
	Method, Save  string
	Auto, NoRetry bool
}

// Connect is a transient login, including explicit --try-keys probes.
func (l *Live) Connect(id, user, password string) string {
	method := "key"
	if password != "" {
		method = "password"
	}
	return l.Login(id, user, password, LoginOptions{Method: method})
}

func (l *Live) AutoStart(tryKeys bool) {
	for _, p := range l.Profiles() {
		if p.Auto {
			method := "key"
			if p.Saved() {
				method = "saved"
			}
			l.Login(p.ID, "", "", LoginOptions{Method: method, Auto: true, NoRetry: p.NoRetry})
		} else if tryKeys && !p.Saved() {
			l.Connect(p.ID, "", "")
		}
	}
}

// configMu serializes login, forget and profile changes. Vault and disk I/O
// never hold the sampling lock. Only this worker gets the credential bytes.
func (l *Live) Login(id, user, password string, opt LoginOptions) string {
	l.configMu.Lock()
	defer l.configMu.Unlock()
	l.mu.RLock()
	busy := l.running[id] != nil
	l.mu.RUnlock()
	if busy {
		return "busy"
	}
	var old connection.Profile
	for _, v := range l.Profiles() {
		if v.ID == id {
			old = v
			break
		}
	}
	p := old
	if user != "" {
		p.User = user
	}
	if !p.Valid() || old.Saved() != (opt.Method == "saved") || (opt.Method != "password" && opt.Save != "") {
		return "invalid"
	}
	var secret []byte
	p.Auto, p.NoRetry = opt.Auto, opt.NoRetry
	switch opt.Method {
	case "password":
		if password == "" {
			return "invalid"
		}
		p.Login = opt.Save
		if p.Login != "" {
			if !p.Saved() || l.vault == nil || len(password) > maxBlob {
				return "invalid"
			}
			p.Ref = rand.Text()
		} else if opt.Auto {
			return "invalid"
		}
		secret = []byte(password)
	case "key":
		p.Login = "key"
	case "saved":
		if password != "" || p.User != old.User {
			return "invalid"
		}
		var err error
		if l.vault != nil {
			secret, err = l.vault.get(target(old))
		}
		if err != nil || len(secret) == 0 {
			clear(secret)
			reason := "vault_failed"
			if errors.Is(err, errMissing) {
				reason = "credential_missing"
			}
			l.mu.Lock()
			l.nodes[id] = model.Node{ID: id, Owner: p.User, Status: reason}
			l.mu.Unlock()
			return reason
		}
	default:
		return "invalid"
	}
	ctx, cancel := context.WithCancel(context.Background())
	w := &worker{
		cancel: cancel, idle: map[int]int64{}, noRetry: opt.NoRetry,
		savingPassword: p.Saved(),
		pending:        p != old && (p.Saved() || opt.Auto || old.Login != ""),
	}
	l.mu.Lock()
	delete(l.loginErrors, id)
	l.running[id] = w
	l.nodes[id] = model.Node{ID: id, Status: "connecting", Owner: p.User}
	l.mu.Unlock()
	go l.monitor(ctx, w, p, secret)
	return ""
}

func (l *Live) current(w *worker, id string) bool {
	l.mu.RLock()
	defer l.mu.RUnlock()
	return l.running[id] == w
}
func (l *Live) warn(id, reason string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.loginErrors[id] = reason
}
func (l *Live) saveProfiles(ps []connection.Profile) error {
	if err := connection.Save(l.path, ps); err != nil {
		return err
	}
	l.mu.Lock()
	l.profiles = ps
	l.mu.Unlock()
	return nil
}

// Commit new settings once, after the first verified sample. A late frame
// after disconnect or forget must never recreate a deleted credential.
func (l *Live) remember(w *worker, p connection.Profile, secret []byte) {
	l.configMu.Lock()
	defer l.configMu.Unlock()
	if !l.current(w, p.ID) {
		return
	}
	ps := l.Profiles()
	for i, old := range ps {
		if old.ID != p.ID {
			continue
		}
		created := p.Saved() && !old.Saved()
		if created && l.vault.put(target(p), secret, p.Login) != nil {
			l.warn(p.ID, "vault_failed")
			return
		}
		ps[i] = p
		if l.saveProfiles(ps) != nil {
			if created && l.erase(p) != nil {
				l.warn(p.ID, "cleanup_failed")
				return
			}
			l.warn(p.ID, "save_failed")
		}
		return
	}
}

func (l *Live) disableAuto(w *worker, id string) {
	l.configMu.Lock()
	defer l.configMu.Unlock()
	if !l.current(w, id) {
		return
	}
	ps := l.Profiles()
	for i, p := range ps {
		if p.ID == id && p.Auto {
			ps[i].Auto = false
			if l.saveProfiles(ps) != nil {
				l.warn(id, "save_failed")
			}
			return
		}
	}
}

func (l *Live) erase(p connection.Profile) error {
	if l.vault == nil {
		return errMissing
	}
	return l.vault.delete(target(p))
}

// Empty id is reserved for the explicit, separately confirmed forget_all action.
func (l *Live) Forget(id string) string {
	l.configMu.Lock()
	defer l.configMu.Unlock()
	ps := l.Profiles()
	found := false
	problem := ""
	for i, p := range ps {
		if id != "" && p.ID != id {
			continue
		}
		l.mu.Lock()
		w := l.running[p.ID]
		pending := w != nil && w.pending && w.savingPassword
		if pending || p.Saved() {
			l.stop(p.ID)
		}
		l.mu.Unlock()
		if !p.Saved() {
			continue
		}
		if l.erase(p) != nil {
			problem = "vault_failed"
			l.warn(p.ID, problem)
			continue
		}
		ps[i].Ref, ps[i].Login, ps[i].Auto, ps[i].NoRetry = "", "", false, false
		found = true
	}
	if found && l.saveProfiles(ps) != nil {
		return "save_failed"
	}
	if !found && id != "" && problem == "" {
		return "missing"
	}
	return problem
}
