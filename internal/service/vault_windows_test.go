package service

import (
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"testing"
)

func TestWindowsVault(t *testing.T) {
	if os.Getenv("COMPUTEHUB_TEST_VAULT") != "1" {
		t.Skip("opt in to a disposable Windows credential")
	}
	v := systemVault()
	for _, mode := range []string{"session", "local"} {
		t.Run(mode, func(t *testing.T) {
			name := "ComputeHub/Test/" + rand.Text()
			b := []byte("fixture-测试-" + rand.Text())
			if err := v.put(name, b, mode); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := v.delete(name); err != nil {
					t.Error(err)
				}
			})
			got, err := v.get(name)
			if err != nil || !bytes.Equal(got, b) {
				t.Fatal("credential round trip failed", err)
			}
			clear(got)
			if err := v.delete(name); err != nil {
				t.Fatal(err)
			}
			if _, err := v.get(name); !errors.Is(err, errMissing) {
				t.Fatal("test record was not deleted", err)
			}
		})
	}
}
