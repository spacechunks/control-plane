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

package worker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/service/server/job"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

type DeleteMinigameServerWorker struct {
	river.WorkerDefaults[job.DeleteMinigameServer]
	logger              *slog.Logger
	serverRepo          server.MinigameRepository
	clusterSet          kube.ClusterSet
	namespace           string
	imagePullSecretName string
}

func NewDeleteMinigameServerWorker(
	logger *slog.Logger,
	serverRepo server.MinigameRepository,
	clusterSet kube.ClusterSet,
	namespace string,
	imagePullSecretName string,
) *DeleteMinigameServerWorker {
	return &DeleteMinigameServerWorker{
		logger:              logger,
		serverRepo:          serverRepo,
		clusterSet:          clusterSet,
		namespace:           namespace,
		imagePullSecretName: imagePullSecretName,
	}
}

func (w DeleteMinigameServerWorker) Work(ctx context.Context, riverJob *river.Job[job.DeleteMinigameServer]) error {
	err := w.doWork(ctx, riverJob)
	if err != nil && riverJob.Attempt >= riverJob.MaxAttempts {
		// if job gets canceled because of running into a timeout the ctx will be canceled.
		// reusing ctx and using it to make DB calls will not work. the ctx is already dead
		// and no calls to the db will be made.
		// use a new context derived from ctx that does not share the parent's timeout to avoid this.
		dbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()

		update := server.UpdateMinigameServerDBArgs{
			ID:        riverJob.Args.ServerID,
			State:     new(server.ServerStateError),
			UpdatedAt: time.Now(),
		}

		if _, err := w.serverRepo.UpdateMinigameServer(dbCtx, update, nil); err != nil {
			w.logger.ErrorContext(
				ctx,
				"error updating server state",
				"server_id", riverJob.Args.ServerID,
				"err", err,
			)
		}
		return err
	}
	return err
}

func (w DeleteMinigameServerWorker) doWork(ctx context.Context, riverJob *river.Job[job.DeleteMinigameServer]) error {
	serv, err := w.serverRepo.MinigameServerByID(ctx, riverJob.Args.ServerID)
	if err != nil {
		if errors.Is(err, server.ErrServerNotFound) {
			return river.JobCancel(server.ErrServerNotFound)
		}
		return fmt.Errorf("server by id: %w", err)
	}

	w.logger.InfoContext(ctx, "deleting minigame server", "server_id", serv.ID)

	var (
		labels = map[string]string{
			"server.chunks.cloud/minigame-server-id": serv.ID,
		}
	)

	clientset, ok := w.clusterSet[serv.Cluster.Name]
	if !ok {
		return fmt.Errorf("cluster %s not found in cluster set", serv.Cluster.Name)
	}

	kubeSvc := kube.NewClient(clientset, w.namespace, w.imagePullSecretName)

	if err := kubeSvc.DeleteJob(ctx, labels); err != nil {
		return fmt.Errorf("delete job: %w", err)
	}

	if err := kubeSvc.DeleteNodePortService(ctx, labels); err != nil {
		return fmt.Errorf("delete node port: %w", err)
	}

	if _, err := w.serverRepo.DeleteMinigameServer(ctx, serv.ID); err != nil {
		return fmt.Errorf("delete server: %w", err)
	}

	return nil
}
