// Package connection owns local SSH configuration and transports.
package connection

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Profile struct {
	ID       string `json:"id"`
	Host     string `json:"host"`
	User     string `json:"user"`
	Port     int    `json:"port"`
	Imported bool   `json:"imported,omitempty"`
	Login    string `json:"login,omitempty"`
	Ref      string `json:"credentialRef,omitempty"`
	Auto     bool   `json:"autoConnect,omitempty"`
	NoRetry  bool   `json:"noRetry,omitempty"`
}

var safe = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.:-]{0,127}$")
var userName = regexp.MustCompile("^[a-zA-Z0-9_][a-zA-Z0-9_.@-]{0,127}$")

func (p Profile) Saved() bool { return p.Login == "session" || p.Login == "local" }

func (p Profile) Valid() bool {
	switch p.Login {
	case "":
		if p.Auto {
			return false
		}
	case "key":
	case "session", "local":
		if !safe.MatchString(p.Ref) {
			return false
		}
	default:
		return false
	}
	if !p.Saved() && p.Ref != "" {
		return false
	}
	return safe.MatchString(p.ID) && safe.MatchString(p.Host) && userName.MatchString(p.User) && p.Port > 0 && p.Port <= 65535
}

func Load(path string) ([]Profile, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return []Profile{}, nil
	}
	if err != nil {
		return nil, err
	}
	var profiles []Profile
	if json.Unmarshal(b, &profiles) != nil {
		return nil, errors.New("invalid server list")
	}
	seen := map[string]bool{}
	for _, p := range profiles {
		if !p.Valid() || seen[p.ID] {
			return nil, errors.New("invalid or duplicate server")
		}
		seen[p.ID] = true
	}
	return profiles, nil
}
func Save(path string, profiles []Profile) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".nodes-")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(profiles)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}

// Discover explicit aliases only. OpenSSH resolves account, hostname, port and defaults.
func aliases(path string, seen map[string]bool, ids *[]string, depth int) {
	if depth > 6 || seen[path] || len(seen) >= 128 {
		return
	}
	seen[path] = true
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(strings.TrimPrefix(strings.SplitN(scanner.Text(), "#", 2)[0], "\ufeff"))
		fields := strings.Fields(strings.Replace(line, "=", " ", 1))
		if len(fields) < 2 {
			continue
		}
		for _, v := range fields[1:] {
			v = strings.Trim(v, "\"")
			switch strings.ToLower(fields[0]) {
			case "host":
				if safe.MatchString(v) && len(*ids) < 128 {
					*ids = append(*ids, v)
				}
			case "include":
				home, _ := os.UserHomeDir()
				if strings.HasPrefix(v, "~/") {
					v = filepath.Join(home, v[2:])
				} else if !filepath.IsAbs(v) {
					v = filepath.Join(home, ".ssh", v)
				}
				matches, _ := filepath.Glob(v)
				for _, m := range matches {
					aliases(m, seen, ids, depth+1)
				}
			}
		}
	}
}
func Discover(ctx context.Context) ([]Profile, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(home, ".ssh", "config")
	if _, err := os.Stat(path); err != nil {
		return nil, err
	}
	var ids []string
	aliases(path, map[string]bool{}, &ids, 0)
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	seen := map[string]bool{}
	out := []Profile{}
	for _, id := range ids {
		if ctx.Err() != nil {
			break
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		b, err := sshCommand(ctx, "-G", "--", id).Output()
		if err != nil {
			continue
		}
		p := Profile{ID: id, Imported: true}
		direct := true
		for _, line := range strings.Split(string(b), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			switch fields[0] {
			case "user":
				p.User = fields[1]
			case "hostname":
				p.Host = fields[1]
			case "port":
				p.Port, _ = strconv.Atoi(fields[1])
			case "proxyjump", "proxycommand", "hostkeyalias":
				if fields[1] != "none" {
					direct = false
				}
			}
		}
		if !direct || !p.Valid() || strings.EqualFold(p.Host, "github.com") || strings.EqualFold(p.Host, "gitlab.com") {
			continue
		}
		out = append(out, p)
	}
	return out, nil
}
