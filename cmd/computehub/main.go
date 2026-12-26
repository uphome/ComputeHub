package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"time"

	"computehub/internal/alerts"
	"computehub/internal/api"
	"computehub/internal/collector"
	"computehub/internal/connection"
	"computehub/internal/mcp"
	"computehub/internal/service"
	"computehub/internal/store"
)

func main() {
	port := flag.Int("port", 8730, "loopback port")
	noOpen := flag.Bool("no-open", false, "do not open the dashboard in a browser")
	stdio := flag.Bool("mcp", false, "read-only stdio cache client")
	mock := flag.Bool("mock", false, "isolated demo, no SSH")
	importSSH := flag.Bool("import-ssh", false, "import local direct SSH profiles once")
	keys := flag.Bool("try-keys", false, "try OpenSSH once for each registered node")
	flag.Parse()
	if *port < 1 || *port > 65535 || (*mock && (*keys || *importSSH)) || (*stdio && (*mock || *keys || *importSSH)) {
		log.Fatal("invalid port or mode")
	}
	addr := fmt.Sprintf("127.0.0.1:%d", *port)
	if *stdio {
		if err := mcp.Serve(os.Stdin, os.Stdout, func() (service.Overview, error) { return mcp.Read(addr) }); err != nil {
			log.Fatal("stdio closed")
		}
		return
	}
	// Interactive Windows builds have no console. Keep --mcp and --no-open unattended.
	failStartup := func(message string, err error) {
		if !*noOpen {
			showLaunchError(message)
		}
		log.Fatalf("%s (%v)", message, err)
	}
	listener, err := net.Listen("tcp4", addr)
	if err != nil {
		if !*importSSH && !*keys && running(addr, *mock) {
			log.Printf("ComputeHub is already running at http://%s/", addr)
			launch(addr, *noOpen)
			return
		}
		failStartup("无法监听 "+addr+"，请检查端口占用或使用 --port 指定其他端口。", err)
	}
	defer listener.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	h := store.New(300)
	now := time.Now().Truncate(time.Second)
	var source collector.Source
	var live *service.Live
	var alertPath string
	if *mock {
		source = collector.Mock{Start: now}
		for i := 299; i > 0; i-- {
			h.Add(service.Prepare(source.Sample(now.Add(-time.Duration(i) * time.Second))))
		}
	} else {
		dir, err := os.UserConfigDir()
		if err != nil {
			failStartup("无法找到本机用户配置目录。", err)
		}
		alertPath = filepath.Join(dir, "ComputeHub", "alerts.json")
		live, err = service.NewLive(filepath.Join(dir, "ComputeHub", "servers.json"))
		if err != nil {
			failStartup("无法读取服务器列表，请检查 ComputeHub 配置目录中的 servers.json。", err)
		}
		if *importSSH {
			ps, err := connection.Discover(ctx)
			if err != nil {
				failStartup("无法导入本机 SSH 配置。", err)
			}
			for _, p := range ps {
				if code := live.Update([]connection.Profile{p}, ""); code != "" && code != "duplicate" {
					log.Fatal(code)
				}
			}
		}
		live.AutoStart(*keys)
		source = live
		log.Printf("Configured nodes: %d", len(live.Profiles()))
	}
	inbox := alerts.New(alertPath)
	go inbox.Run(ctx, alerts.Notify)
	collect := func(t time.Time) {
		s := service.Prepare(source.Sample(t.Truncate(time.Second)))
		s.AlertsVersion = inbox.Observe(s)
		h.Add(s)
	}
	collect(now)
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case t := <-ticker.C:
				collect(t)
			}
		}
	}()
	commands := make(chan string, 1)
	handler := api.Dashboard(h, live, addr, commands, inbox)
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}

	log.Printf("ComputeHub | mock=%t | http://%s", *mock, addr)
	go launch(addr, *noOpen)
	served := make(chan error, 1)
	go func() { served <- srv.Serve(listener) }()
	var action string
	select {
	case <-ctx.Done():
	case action = <-commands:
	case err := <-served:
		if err != nil && err != http.ErrServerClosed {
			log.Print(err)
		}
	}
	stop()
	// Close long-running event streams before starting a replacement.
	srv.Close()
	listener.Close()
	if live != nil {
		live.Close()
	}
	if action == "restart" {
		if err := restart(*port, *mock); err != nil {
			log.Fatalf("Restart failed: %v", err)
		}
	}
}

// Only reuse the current dashboard's port and mode. Never replay one-shot
// flags such as --try-keys or --import-ssh, or accept arguments from HTTP.
func restart(port int, mock bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	args := []string{"--no-open", "--port", strconv.Itoa(port)}
	if mock {
		args = append(args, "--mock")
	}
	cmd := exec.Command(exe, args...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
