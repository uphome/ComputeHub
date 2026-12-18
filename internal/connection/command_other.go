//go:build !windows

package connection

import (
	"context"
	"os/exec"
)

func sshCommand(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "ssh", args...)
}
