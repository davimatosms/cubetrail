// Command relay is the server between a computer with CubeTrail and the phones paired with it.
// It serves the page of the phone and passes encrypted messages along.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/davimatosms/cubetrail/internal/relay"
	"github.com/davimatosms/cubetrail/web"
)

func main() {
	// Local by default, because the HTTPS comes from a proxy in front of it.
	address := flag.String("addr", "127.0.0.1:4830", "address where the relay listens, behind a proxy with HTTPS")
	flag.Parse()
	if err := run(*address); err != nil {
		slog.Error("the relay stopped", "error", err)
		os.Exit(1)
	}
}

func run(address string) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	page, err := relay.Page(web.Files())
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	(&relay.Server{}).Register(mux)
	mux.Handle("GET /", page)
	server := &http.Server{Addr: address, Handler: mux, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute, MaxHeaderBytes: 16 << 10}
	failed := make(chan error, 1)
	go func() { failed <- server.ListenAndServe() }()
	slog.Info("relay started", "address", address)
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	// The connections of the phones never end by themselves, and both sides connect again.
	if err := server.Close(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
