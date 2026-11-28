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
	Name   string
	Labels map[string]string
	Image  string
	// flavor
	// image
}

type Service interface {
	CreateMinigameServer(ctx context.Context, args CreateMinigameServerArgs) (Server, error)
	DeleteMinigameServer(ctx context.Context, id string) (Server, error)
	ServerByID(ctx context.Context, id string) (Server, error)
}

type Backend struct {
	logger      *slog.Logger
	serverRepo  Repository
	clusterRepo kube.ClusterRepository
	clusterSet  kube.ClusterSet
	namespace   string
	q           *queue.RiverClient
}

func NewService(
	logger *slog.Logger,
	serverRepo Repository,
	clusterRepo kube.ClusterRepository,
	clusterSet kube.ClusterSet,
	namespace string,
	q *queue.RiverClient,
) *Backend {
	return &Backend{
		logger:      logger,
		serverRepo:  serverRepo,
		clusterRepo: clusterRepo,
		clusterSet:  clusterSet,
		namespace:   namespace,
		q:           q,
	}
}

func (s Backend) CreateMinigameServer(ctx context.Context, args CreateMinigameServerArgs) (Server, error) {
	cluster, err := s.clusterRepo.BestCluster(ctx)
	if err != nil {
		return Server{}, fmt.Errorf("best cluster: %w", err)
	}

	dbArgs := CreateServerDBArgs{
		ID:        uuid.NewV7().String(),
		Name:      args.Name,
		ClusterID: cluster.ID,
		Labels:    args.Labels,
		Type:      ServerTypeMinigame,
		State:     ServerStateCreating,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		ImageURL:  args.Image,
	}

	server, err := s.serverRepo.CreateServer(ctx, dbArgs, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "minigame_server_v1",
		},
		Args: job.CreateMinigameServer{
			ServerID: dbArgs.ID,
		},
		Fn: s.q.InsertJobTX,
	})
	if err != nil {
		return Server{}, fmt.Errorf("create: %w", err)
	}

	return server, nil
}

func (s Backend) DeleteMinigameServer(ctx context.Context, id string) (Server, error) {
	return s.serverRepo.UpdateServer(ctx, UpdateServerDBArgs{
		ID:        id,
		State:     new(ServerStateDeleting),
		UpdatedAt: time.Now(),
	}, &queue.JobInsertConfig{
		InsertOpts: &river.InsertOpts{
			Queue: "minigame_server_v1",
		},
		Args: job.DeleteMinigameServer{
			ServerID: id,
		},
		Fn: s.q.InsertJobTX,
	})
}

func (s Backend) ServerByID(ctx context.Context, id string) (Server, error) {
	return s.serverRepo.ServerByID(ctx, id)
}
