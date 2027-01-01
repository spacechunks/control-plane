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

package server

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/job"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
)

type CreateMinigameServerArgs struct {
	Name     string
	Labels   map[string]string
	ImageID  string
	FlavorID string
}

type Service interface {
	CreateMinigameServer(ctx context.Context, args CreateMinigameServerArgs) (Minigame, error)
	DeleteMinigameServer(ctx context.Context, id string) (Minigame, error)
	MinigameServerByID(ctx context.Context, id string) (Minigame, error)
}

type Backend struct {
	logger             *slog.Logger
	minigameServerRepo MinigameRepository
	clusterRepo        kube.ClusterRepository
	clusterSet         kube.ClusterSet
	namespace          string
	q                  *queue.RiverClient
}

func NewService(
	logger *slog.Logger,
	serverRepo MinigameRepository,
	clusterRepo kube.ClusterRepository,
	clusterSet kube.ClusterSet,
	namespace string,
	q *queue.RiverClient,
) *Backend {
	return &Backend{
		logger:             logger,
		minigameServerRepo: serverRepo,
		clusterRepo:        clusterRepo,
		clusterSet:         clusterSet,
		namespace:          namespace,
		q:                  q,
	}
}

func (s Backend) CreateMinigameServer(ctx context.Context, args CreateMinigameServerArgs) (Minigame, error) {
	cluster, err := s.clusterRepo.BestCluster(ctx)
	if err != nil {
		return Minigame{}, fmt.Errorf("best cluster: %w", err)
	}

	dbArgs := CreateMinigameServerDBArgs{
		ID:        uuid.NewV7().String(),
		Name:      args.Name,
		ClusterID: cluster.ID,
		Labels:    args.Labels,
		State:     ServerStateCreating,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ImageID:   args.ImageID,
		FlavorID:  args.FlavorID,
	}

	server, err := s.minigameServerRepo.CreateMinigameServer(ctx, dbArgs, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "create_minigame_server_v1",
		},
		Args: job.CreateMinigameServer{
			ServerID: dbArgs.ID,
		},
		Fn: s.q.InsertJobTX,
	})
	if err != nil {
		return Minigame{}, fmt.Errorf("create: %w", err)
	}

	return server, nil
}

func (s Backend) DeleteMinigameServer(ctx context.Context, id string) (Minigame, error) {
	return s.minigameServerRepo.UpdateMinigameServer(ctx, UpdateMinigameServerDBArgs{
		ID:        id,
		State:     new(ServerStateDeleting),
		UpdatedAt: time.Now(),
	}, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "delete_minigame_server_v1",
		},
		Args: job.DeleteMinigameServer{
			ServerID: id,
		},
		Fn: s.q.InsertJobTX,
	})
}

func (s Backend) MinigameServerByID(ctx context.Context, id string) (Minigame, error) {
	return s.minigameServerRepo.MinigameServerByID(ctx, id)
}
