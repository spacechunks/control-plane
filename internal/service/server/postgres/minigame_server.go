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

package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/postgres/query"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/speakeasy-api/openapi/errors"
)

type minigameServerRelationsRow struct {
	Server  query.MinigameServer
	Cluster query.Cluster
	Image   query.Image
	Flavor  query.Flavor
}

func (db DB) CreateMinigameServer(
	ctx context.Context,
	args server.CreateMinigameServerDBArgs,
	jobCfg *queue.JobInsertConfig,
) (server.Minigame, error) {
	var ret server.Minigame

	err := db.doTX(ctx, func(tx pgx.Tx, q *query.Queries) error {
		var labels []byte
		labels, err := json.Marshal(args.Labels)
		if err != nil {
			return fmt.Errorf("marshal labels: %w", err)
		}

		params := query.CreateMinigameServerParams{
			ID:        args.ID,
			Name:      args.Name,
			State:     query.ServerState(strings.ToUpper(args.State.String())),
			Labels:    labels,
			CreatedAt: args.CreatedAt,
			UpdatedAt: args.UpdatedAt,
			ClusterID: new(args.ClusterID),
			ImageID:   args.ImageID,
			FlavorID:  args.FlavorID,
		}

		if err := q.CreateMinigameServer(ctx, params); err != nil {
			return fmt.Errorf("create: %w", err)
		}

		r, err := q.MinigameServerByID(ctx, args.ID)
		if err != nil {
			return fmt.Errorf("server by id: %w", err)
		}

		// FIXME: unit-of-work
		if jobCfg != nil {
			if _, err := jobCfg.Fn(ctx, tx, jobCfg.Args, jobCfg.InsertOpts); err != nil {
				return fmt.Errorf("insert job: %w", err)
			}
		}

		ret, err = toDomainServer(minigameServerRelationsRow{
			Server:  r.MinigameServer,
			Cluster: r.Cluster,
			Image:   r.Image,
			Flavor:  r.Flavor,
		})
		if err != nil {
			return fmt.Errorf("to domain: %w", err)
		}

		return nil
	})
	if err != nil {
		return server.Minigame{}, err
	}

	return ret, nil
}

func (db DB) MinigameServerByID(ctx context.Context, id string) (server.Minigame, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return server.Minigame{}, fmt.Errorf("queries: %w", err)
	}
	defer release()

	r, err := q.MinigameServerByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return server.Minigame{}, server.ErrServerNotFound
		}
		return server.Minigame{}, fmt.Errorf("get: %w", err)
	}

	ret, err := toDomainServer(minigameServerRelationsRow{
		Server:  r.MinigameServer,
		Cluster: r.Cluster,
		Image:   r.Image,
		Flavor:  r.Flavor,
	})
	if err != nil {
		return server.Minigame{}, fmt.Errorf("to domain: %w", err)
	}

	return ret, nil
}

func (db DB) UpdateMinigameServer(
	ctx context.Context,
	args server.UpdateMinigameServerDBArgs,
	jobCfg *queue.JobInsertConfig,
) (server.Minigame, error) {
	var ret server.Minigame

	if err := db.doTX(ctx, func(tx pgx.Tx, q *query.Queries) error {
		old, err := q.MinigameServerByID(ctx, args.ID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return server.ErrServerNotFound
			}
			return fmt.Errorf("server by id: %w", err)
		}

		update := query.UpdateServerParams{
			ID:        old.MinigameServer.ID,
			State:     old.MinigameServer.State,
			Address:   old.MinigameServer.Address,
			Port:      old.MinigameServer.Port,
			UpdatedAt: args.UpdatedAt,
		}

		if args.State != nil {
			update.State = query.ServerState(strings.ToUpper(args.State.String()))
		}

		if args.Network != nil {
			update.Address = &args.Network.Addr
			update.Port = pgtype.Int4{
				Int32: int32(args.Network.Port),
				Valid: true,
			}
		}

		if err := q.UpdateServer(ctx, update); err != nil {
			return fmt.Errorf("update: %w", err)
		}

		r, err := q.MinigameServerByID(ctx, args.ID)
		if err != nil {
			return fmt.Errorf("server by id after update: %w", err)
		}

		// FIXME: unit-of-work
		if jobCfg != nil {
			if _, err := jobCfg.Fn(ctx, tx, jobCfg.Args, jobCfg.InsertOpts); err != nil {
				return fmt.Errorf("insert job: %w", err)
			}
		}

		ret, err = toDomainServer(minigameServerRelationsRow{
			Server:  r.MinigameServer,
			Cluster: r.Cluster,
			Image:   r.Image,
			Flavor:  r.Flavor,
		})
		if err != nil {
			return fmt.Errorf("to domain: %w", err)
		}

		return nil
	}); err != nil {
		return server.Minigame{}, err
	}

	return ret, nil
}

func (db DB) DeleteMinigameServer(ctx context.Context, id string) (server.Minigame, error) {
	var ret server.Minigame
	if err := db.doTX(ctx, func(tx pgx.Tx, q *query.Queries) error {
		r, err := q.MinigameServerByID(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return server.ErrServerNotFound
			}
			return fmt.Errorf("server by id: %w", err)
		}

		if err := q.DeleteMinigameServer(ctx, id); err != nil {
			return fmt.Errorf("update: %w", err)
		}

		ret, err = toDomainServer(minigameServerRelationsRow{
			Server:  r.MinigameServer,
			Cluster: r.Cluster,
			Image:   r.Image,
			Flavor:  r.Flavor,
		})
		if err != nil {
			return fmt.Errorf("to domain: %w", err)
		}

		return nil
	}); err != nil {
		return server.Minigame{}, err
	}

	return ret, nil
}
