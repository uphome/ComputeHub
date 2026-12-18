package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"time"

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
	listener, err := net.Listen("tcp4", addr)
	if err != nil {
		if !*importSSH && !*keys && running(addr, *mock) {
			log.Printf("ComputeHub is already running at http://%s/", addr)
			launch(addr, *noOpen)
			return
		}
		log.Fatalf("Cannot listen on %s. Choose another --port. %v", addr, err)
	}
	defer listener.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	h := store.New(300)
	now := time.Now().Truncate(time.Second)
	var source collector.Source
	var handler http.Handler
	if *mock {
		source = collector.Mock{Start: now}
		for i := 299; i > 0; i-- {
			h.Add(service.Prepare(source.Sample(now.Add(-time.Duration(i) * time.Second))))
		}
		handler = api.New(h)
	} else {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		live, err := service.NewLive(filepath.Join(dir, "ComputeHub", "servers.json"))
		if err != nil {
			log.Fatal(err)
		}
		defer live.Close()
		if *importSSH {
			ps, err := connection.Discover(ctx)
			if err != nil {
				log.Fatal("SSH config unavailable")
			}
			for _, p := range ps {
				if code := live.Update([]connection.Profile{p}, ""); code != "" && code != "duplicate" {
					log.Fatal(code)
				}
			}
		}
		if *keys {
			for _, p := range live.Profiles() {
				live.Connect(p.ID, "", "")
			}
		}
		source = live
		handler = api.Live(h, live, addr)
		log.Printf("Configured nodes: %d", len(live.Profiles()))
	}
	collect := func(t time.Time) { h.Add(service.Prepare(source.Sample(t.Truncate(time.Second)))) }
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
	srv := &http.Server{Handler: handler, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	go func() { <-ctx.Done(); srv.Close() }()
	log.Printf("ComputeHub | mock=%t | http://%s", *mock, addr)
	go launch(addr, *noOpen)
	if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
