package connection

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Pipes carries the fixed probe protocol only. Cancel its context to tear down SSH.
type Pipes struct {
	In   io.WriteCloser
	Out  io.Reader
	Wait func() string
}

const (
	Auth    = "auth_required"
	HostKey = "host_key"
	Network = "unreachable"
	Probe   = "probe_failed"
)

func Open(ctx context.Context, p Profile, password, command string) (Pipes, string) {
	if password == "" {
		return openSSH(ctx, p, command)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return Pipes{}, HostKey
	}
	verify, err := knownhosts.New(filepath.Join(home, ".ssh", "known_hosts"))
	if err != nil {
		return Pipes{}, HostKey
	}
	return passwordSSH(ctx, p, password, command, verify)
}

func passwordSSH(ctx context.Context, p Profile, password, command string, verify ssh.HostKeyCallback) (Pipes, string) {
	addr := net.JoinHostPort(p.Host, strconv.Itoa(p.Port))
	d := net.Dialer{Timeout: 7 * time.Second}
	raw, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return Pipes{}, Network
	}
	context.AfterFunc(ctx, func() { raw.Close() })
	raw.SetDeadline(time.Now().Add(12 * time.Second))
	cfg := &ssh.ClientConfig{User: p.User, HostKeyCallback: verify, Auth: []ssh.AuthMethod{ssh.Password(password)},
		HostKeyAlgorithms: []string{ssh.KeyAlgoED25519, ssh.KeyAlgoECDSA256, ssh.KeyAlgoECDSA384, ssh.KeyAlgoECDSA521, ssh.KeyAlgoRSASHA512, ssh.KeyAlgoRSASHA256}}
	conn, ch, req, err := ssh.NewClientConn(raw, addr, cfg)
	if err != nil {
		raw.Close()
		var keyErr *knownhosts.KeyError
		var revoked *knownhosts.RevokedError
		if errors.As(err, &keyErr) || errors.As(err, &revoked) {
			return Pipes{}, HostKey
		}
		if strings.Contains(err.Error(), "unable to authenticate") {
			return Pipes{}, Auth
		}
		return Pipes{}, Network
	}
	cli := ssh.NewClient(conn, ch, req)
	session, err := cli.NewSession()
	if err != nil {
		cli.Close()
		return Pipes{}, Probe
	}
	in, _ := session.StdinPipe()
	out, _ := session.StdoutPipe()
	if err = session.Start(command); err != nil {
		cli.Close()
		return Pipes{}, Probe
	}
	raw.SetDeadline(time.Time{})
	return Pipes{in, out, func() string { session.Wait(); cli.Close(); return Probe }}, ""
}

// Batch mode uses the system client for existing identities/agents. Disable all
// forwarding, interactive prompts and multiplexed sessions for this connection.
func openSSH(ctx context.Context, p Profile, command string) (Pipes, string) {
	dest := p.Host
	args := []string{"-T", "-oBatchMode=yes", "-oStrictHostKeyChecking=yes", "-oUpdateHostKeys=no", "-oClearAllForwardings=yes", "-oForwardAgent=no", "-oForwardX11=no", "-oPermitLocalCommand=no", "-oRemoteCommand=none", "-oControlPath=none", "-oConnectTimeout=7", "-oServerAliveInterval=8", "-oServerAliveCountMax=2", "-oProxyCommand=none", "-p", strconv.Itoa(p.Port), "-l", p.User, "-oHostName=" + p.Host}
	if p.Imported {
		dest = p.ID
	} else {
		args = append(args, "-F", "none")
	}
	args = append(args, "--", dest, command)
	cmd := sshCommand(ctx, args...)
	cmd.WaitDelay = 2 * time.Second
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return Pipes{}, "ssh_missing"
	}
	return Pipes{in, out, func() string {
		err := cmd.Wait()
		msg := strings.ToLower(stderr.String())
		if strings.Contains(msg, "permission denied") {
			return Auth
		}
		if strings.Contains(msg, "host key") || strings.Contains(msg, "identification has changed") {
			return HostKey
		}
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() == 255 {
			return Network
		}
		return Probe
	}}, ""
}
