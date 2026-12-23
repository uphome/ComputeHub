package service

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"testing"
	"testing/synctest"
	"time"

	"computehub/internal/connection"
	"computehub/internal/model"
)

type testVault map[string]string

func (v testVault) put(name string, b []byte, mode string) error {
	if v == nil {
		return os.ErrPermission
	}
	v[name] = string(b)
	return nil
}
func (v testVault) get(name string) ([]byte, error) {
	if b, ok := v[name]; ok {
		return []byte(b), nil
	}
	return nil, errMissing
}
func (v testVault) delete(name string) error { delete(v, name); return nil }

func TestLoginLifecycle(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := retryFixture(t)
		v := testVault{}
		l.vault = v
		const secret = "synthetic-secret"
		calls := 0
		stream := func(ctx context.Context, p connection.Profile, pass string, emit func(model.Node)) string {
			calls++
			if pass != secret || p.User != "other" {
				t.Error("wrong credentials")
			}
			emit(frame())
			<-ctx.Done()
			return connection.Network
		}
		l.stream = stream
		l.AutoStart(false)
		if l.Login("sample", "other", secret, LoginOptions{Method: "password", Auto: true}) != "invalid" {
			t.Fatal("auto with transient credential")
		}
		if code := l.Login("sample", "other", secret, LoginOptions{Method: "password", Auto: true, Save: "local", NoRetry: true}); code != "" {
			t.Fatal(code)
		}
		synctest.Wait()
		p := l.Profiles()[0]
		if calls != 1 || v[target(p)] != secret || !p.Auto || !p.NoRetry || p.User != "other" {
			t.Fatal("settings not bound")
		}
		changed := p
		changed.Port++
		if target(changed) == target(p) {
			t.Fatal("endpoint collision")
		}
		data, err := os.ReadFile(l.path)
		snapshot, _ := json.Marshal(l.Sample(time.Now()))
		if err != nil || bytes.Contains(data, []byte(secret)) || bytes.Contains(snapshot, []byte(secret)) || bytes.Contains(snapshot, []byte(p.Ref)) {
			t.Fatal("sensitive data in storage or response")
		}
		l.Close()
		synctest.Wait()
		next, err := NewLive(l.path)
		if err != nil {
			t.Fatal(err)
		}
		defer next.Close()
		next.vault = v
		next.stream = stream
		next.AutoStart(true)
		synctest.Wait()
		if calls != 2 || !next.Sample(time.Now()).Nodes[0].Online {
			t.Fatal("startup login failed")
		}
		next.Disconnect("sample")
		if next.Login("sample", "another", "", LoginOptions{Method: "saved"}) != "invalid" {
			t.Fatal("username changed")
		}
		if next.Forget("sample") != "" || len(v) != 0 || next.Profiles()[0].Auto {
			t.Fatal("forget")
		}
		next.AutoStart(false)
		synctest.Wait()
		if calls != 2 {
			t.Fatal("automatic login after forget")
		}
	})
}

func TestKeyAutoStart(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := retryFixture(t)
		defer l.Close()
		l.vault = nil
		calls := 0
		l.stream = func(ctx context.Context, p connection.Profile, pass string, emit func(model.Node)) string {
			calls++
			if pass != "" {
				t.Error("unexpected password")
			}
			emit(frame())
			<-ctx.Done()
			return connection.Network
		}
		if code := l.Login("sample", "", "", LoginOptions{Method: "key", Auto: true}); code != "" {
			t.Fatal(code)
		}
		synctest.Wait()
		l.Disconnect("sample")
		if l.Forget("") != "" || !l.Profiles()[0].Auto {
			t.Fatal("key affected by forget")
		}
		l.AutoStart(false)
		synctest.Wait()
		if calls != 2 {
			t.Fatal("startup with key")
		}
	})
}

func TestLoginFailures(t *testing.T) {
	for _, reason := range []string{connection.Auth, connection.HostKey, connection.Network} {
		t.Run(reason, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				l := retryFixture(t)
				defer l.Close()
				v := testVault{}
				l.vault = v
				calls := 0
				l.stream = func(ctx context.Context, p connection.Profile, pass string, emit func(model.Node)) string {
					calls++
					if calls > 1 {
						emit(frame())
					}
					return reason
				}
				login := func() {
					if code := l.Login("sample", "", "fake", LoginOptions{Method: "password", Save: "session", Auto: true, NoRetry: true}); code != "" {
						t.Fatal(code)
					}
					synctest.Wait()
				}
				login()
				if len(v) != 0 || l.Profiles()[0].Auto {
					t.Fatal("saved before sample")
				}
				login()
				time.Sleep(2 * time.Minute)
				if calls != 2 || len(v) != 1 || l.Profiles()[0].Auto != (reason == connection.Network) {
					t.Fatal("retry or startup policy")
				}
				clear(v)
				if l.Login("sample", "", "", LoginOptions{Method: "saved"}) != "credential_missing" || calls != 2 {
					t.Fatal("missing password fallback")
				}
				if l.Forget("") != "" || l.Profiles()[0].Saved() {
					t.Fatal("clear expired reference")
				}
			})
		})
	}
}

func TestSaveFailureAndLateSample(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := retryFixture(t)
		defer l.Close()
		l.vault = testVault(nil)
		l.stream = func(ctx context.Context, p connection.Profile, pass string, emit func(model.Node)) string {
			emit(frame())
			<-ctx.Done()
			return connection.Network
		}
		opt := LoginOptions{Method: "password", Save: "local", Auto: true}
		login := func() {
			if code := l.Login("sample", "", "fake", opt); code != "" {
				t.Fatal(code)
			}
			synctest.Wait()
		}
		login()
		n := l.Sample(time.Now()).Nodes[0]
		if !n.Online || n.LoginError != "vault_failed" || n.Auto || n.Login != "" {
			t.Fatal("silent save failure")
		}
		l.Disconnect("sample")
		v := testVault{}
		l.vault = v
		healthy := l.stream
		l.stream = func(ctx context.Context, p connection.Profile, pass string, emit func(model.Node)) string {
			<-ctx.Done()
			emit(frame())
			return connection.Network
		}
		login()
		l.Forget("")
		synctest.Wait()
		if len(v) > 0 || l.Profiles()[0].Saved() {
			t.Fatal("late frame saved")
		}
		l.stream = healthy
		login()
		if l.Update(nil, "sample") != "" || len(v) > 0 || len(l.Profiles()) > 0 {
			t.Fatal("remove")
		}
	})
}
