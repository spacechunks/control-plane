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

package queue

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivermigrate"
	"github.com/riverqueue/river/rivertype"
)

type JobInsertConfig struct {
	InsertOpts *river.InsertOpts
	Args       river.JobArgs
	Fn         InsertJobTXFunc
}

type InsertJobTXFunc func(
	ctx context.Context,
	tx pgx.Tx,
	args river.JobArgs,
	opts *river.InsertOpts,
) (*rivertype.JobInsertResult, error)

type Config struct {
	MaxAttempts int `env:"MAX_ATTEMPTS,required"`
}

type RiverClient struct {
	pool  *pgxpool.Pool
	river *river.Client[pgx.Tx]
}

func NewRiverClient(
	logger *slog.Logger,
	cfg Config,
	pool *pgxpool.Pool,
	queues map[string]river.QueueConfig,
	workers *river.Workers,
) (*RiverClient, error) {
	client, err := river.NewClient(riverpgxv5.New(pool), &river.Config{
		Queues:      queues,
		Workers:     workers,
		MaxAttempts: cfg.MaxAttempts,
		Logger:      logger,
	})
	if err != nil {
		return nil, fmt.Errorf("new client: %w", err)
	}

	return &RiverClient{
		pool:  pool,
		river: client,
	}, nil
}

func (c RiverClient) Start(ctx context.Context) error {
	return c.river.Start(ctx)
}

func (c RiverClient) Stop(ctx context.Context) error {
	return c.river.Stop(ctx)
}

func (c RiverClient) InsertJobTX(
	ctx context.Context,
	tx pgx.Tx,
	args river.JobArgs,
	opts *river.InsertOpts,
) (*rivertype.JobInsertResult, error) {
	return c.river.InsertTx(ctx, tx, args, opts)
}

func (c RiverClient) Migrate(ctx context.Context) error {
	lockTx, err := c.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer lockTx.Rollback(context.Background())

	lockID := 67694201337

	// wait until any other instance running River migrations is finished.
	if _, err := lockTx.Exec(
		ctx,
		"SELECT pg_advisory_xact_lock($1)",
		lockID,
	); err != nil {
		return fmt.Errorf("lock: %w", err)
	}

	migrator, err := rivermigrate.New(riverpgxv5.New(c.pool), nil)
	if err != nil {
		return fmt.Errorf("create migrator: %w", err)
	}

	_, err = migrator.Migrate(ctx, rivermigrate.DirectionUp, nil)
	if err != nil {
		return fmt.Errorf("up: %w", err)
	}

	if err := lockTx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
