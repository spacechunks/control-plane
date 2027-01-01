// Control-plane components for chunks.cloud. A Minecraft PaaS provider.
// Copyright (C) 2027  Yannic Bastian Rieger
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published
// by the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/caarlos0/env/v11"
	jobendpointv1alpha1 "github.com/spacechunks/control-plane/internal/service/job/endpoint/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server"
)

type config struct {
	ServerConfig server.Config `envPrefix:"SERVER_"`
}

const maxUploadSize = 1 << 30 // 1 GiB

func main() {
	var (
		ctx    = context.Background()
		logger = slog.New(slog.NewJSONHandler(os.Stdout, nil))
		mux    = http.NewServeMux()

		// TODO: move to job.Init
		jobHandler = jobendpointv1alpha1.NewHandler()
	)

	cfg, err := env.ParseAs[config]()
	if err != nil {
		die(logger, "failed to read config", err)
	}

	// service inits

	if err := server.Init(ctx, logger, mux, cfg.ServerConfig); err != nil {
		die(logger, "failed to initialize server service", err)
	}

	// TODO: move to job.Init
	if err := jobendpointv1alpha1.AddToMux(logger, jobHandler, mux); err != nil {
		die(logger, "failed adding job handlers", err)
	}

	serv := http.Server{
		Addr:              ":8080",
		Handler:           limitBody(mux, maxUploadSize),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second,
		WriteTimeout:      60 * time.Second,
	}

	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		<-c
		_ = serv.Shutdown(ctx)

		if err := server.Stop(ctx); err != nil {
			logger.ErrorContext(ctx, "error stopping server module", "err", err)
		}
	}()

	if err := serv.ListenAndServe(); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			die(logger, "failed to stop server", err)
		}
	}
}

func die(logger *slog.Logger, msg string, err error) {
	logger.Error(msg, "err", err)
	os.Exit(1)
}

func limitBody(next http.Handler, n int64) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, n)
		next.ServeHTTP(w, r)
	})
}
