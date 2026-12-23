// Command ade is the CubeTrail server.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/davimatosms/cubetrail/internal/config"
	"github.com/davimatosms/cubetrail/internal/datadir"
	"github.com/davimatosms/cubetrail/internal/logging"
	"github.com/davimatosms/cubetrail/internal/memory"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	err := run(ctx, os.Args[1:], os.Getenv, os.Stderr)
	if err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
}

// run owns the whole lifecycle: it returns only after everything it opened is closed.
func run(ctx context.Context, args []string, getenv func(string) string, output io.Writer) (err error) {
	cfg, err := config.Load(args, getenv, output)
	if err != nil {
		return err
	}
	logger := logging.New(output, cfg.LogLevel)

	dataDir, err := datadir.Open(cfg.DataDir)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, dataDir.Close()) }()

	store, err := memory.Open(ctx, dataDir.Join("ade.db"))
	if errors.Is(err, context.Canceled) {
		return nil // The user asked to quit while the server was still starting.
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, store.Close()) }()

	logger.Info("servidor iniciado", "data_dir", cfg.DataDir)
	<-ctx.Done()
	logger.Info("servidor encerrado")
	return nil
}
