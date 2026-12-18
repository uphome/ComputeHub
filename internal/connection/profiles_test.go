package connection

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAliases(t *testing.T) {
	dir := t.TempDir()
	config := filepath.Join(dir, "config")
	if err := os.WriteFile(config, []byte("Host * !bad\nHost gpu-a gpu-b # note\nHost=alpha\nInclude "+filepath.ToSlash(filepath.Join(dir, "inc"))+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inc"), []byte("Host gpu-c\n"), 0600); err != nil {
		t.Fatal(err)
	}
	var ids []string
	aliases(config, map[string]bool{}, &ids, 0)
	if strings.Join(ids, ",") != "gpu-a,gpu-b,alpha,gpu-c" {
		t.Fatal(ids)
	}
}
