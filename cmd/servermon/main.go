package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/caarlos0/env/v11"
	"github.com/go-faster/errors"
	"github.com/spacechunks/control-plane/internal/auxiliary/servermon"
)

func main() {
	var (
		cfg         servermon.Config
		logger      = slog.New(slog.NewJSONHandler(os.Stdout, nil))
		ctx, cancel = context.WithCancel(context.Background())
	)

	cfg, err := env.ParseAs[servermon.Config]()
	if err != nil {
		logger.ErrorContext(ctx, "failed to run servermon", "err", err)
		os.Exit(1)
	}

	podDeleter, err := servermon.NewInClusterPodDeleter()
	if err != nil {
		logger.ErrorContext(ctx, "failed to create kubernetes pod deleter", "err", err)
		os.Exit(1)
	}

	mon := servermon.New(
		logger.With("component", "servermon"),
		cfg,
		podDeleter,
	)

	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		s := <-c
		logger.Info("received shutdown signal", "signal", s.String())
		cancel()
	}()

	if err := mon.Run(ctx); err != nil {
		if !errors.Is(err, context.Canceled) {
			logger.ErrorContext(ctx, "failed to run servermon", "err", err)
			os.Exit(1)
		}
	}
}
