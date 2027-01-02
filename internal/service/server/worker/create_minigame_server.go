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
	"regexp"
	"time"

	"github.com/riverqueue/river"
	"github.com/spacechunks/control-plane/internal/eventually"
	"github.com/spacechunks/control-plane/internal/service/server/job"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	corev1 "k8s.io/api/core/v1"
)

type CreateMinigameServerWorker struct {
	river.WorkerDefaults[job.CreateMinigameServer]
	logger                                *slog.Logger
	serverRepo                            server.MinigameRepository
	logTailTimeout                        time.Duration
	podPollTimeout                        time.Duration
	imagePushTimeout                      time.Duration
	clusterSet                            kube.ClusterSet
	namespace                             string
	imagePullSecretName                   string
	supervisorEmptyServerTimeout          time.Duration
	supervisorPlayerMonUnreachableTimeout time.Duration
	imageRegistryEndpoint                 string
}

func NewCreateMinigameServerWorker(
	logger *slog.Logger,
	serverRepo server.MinigameRepository,
	logTailTimeout time.Duration,
	podPollTimeout time.Duration,
	imagePushTimeout time.Duration,
	clusterSet kube.ClusterSet,
	namespace string,
	imagePullSecretName string,
	serverMonPlayerCheckInterval time.Duration,
	supervisorPlayerMonUnreachableTimeout time.Duration,
	imageRegistryEndpoint string,
) *CreateMinigameServerWorker {
	return &CreateMinigameServerWorker{
		logger:                                logger,
		serverRepo:                            serverRepo,
		logTailTimeout:                        logTailTimeout,
		podPollTimeout:                        podPollTimeout,
		imagePushTimeout:                      imagePushTimeout,
		clusterSet:                            clusterSet,
		namespace:                             namespace,
		imagePullSecretName:                   imagePullSecretName,
		supervisorEmptyServerTimeout:          serverMonPlayerCheckInterval,
		supervisorPlayerMonUnreachableTimeout: supervisorPlayerMonUnreachableTimeout,
		imageRegistryEndpoint:                 imageRegistryEndpoint,
	}
}

func (w CreateMinigameServerWorker) Work(ctx context.Context, riverJob *river.Job[job.CreateMinigameServer]) error {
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

func (w CreateMinigameServerWorker) Timeout(*river.Job[job.CreateMinigameServer]) time.Duration {
	return 30 * time.Second // TODO: configurable
}

func (w CreateMinigameServerWorker) doWork(ctx context.Context, riverJob *river.Job[job.CreateMinigameServer]) error {
	serv, err := w.serverRepo.MinigameServerByID(ctx, riverJob.Args.ServerID)
	if err != nil {
		if errors.Is(err, server.ErrServerNotFound) {
			return river.JobCancel(server.ErrServerNotFound)
		}
		return fmt.Errorf("server by id: %w", err)
	}

	err = eventually.Run(ctx, w.imagePushTimeout, 200*time.Millisecond, func(eCtx context.Context) error {
		serv, err = w.serverRepo.MinigameServerByID(eCtx, riverJob.Args.ServerID)
		if err != nil {
			return fmt.Errorf("server by id: %w", err)
		}

		if serv.Image.PushedAt == nil {
			return fmt.Errorf("image %s not pushed yet", serv.Image.ID)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("wait for image push: %w", err)
	}

	imgURL := fmt.Sprintf("%s/%s", w.imageRegistryEndpoint, serv.Image.ID)

	w.logger.InfoContext(ctx,
		"creating minigame server",
		"server_id", serv.ID,
		"image_url", imgURL,
	)

	var (
		labels = map[string]string{
			// these are needed to correlate logs with api resources and projects in our log pipeline
			"chunks.cloud/project-id":    "01a2d698-2692-73f0-a2b7-d5a3bf7bfa7c", // PLACEHOLDER
			"chunks.cloud/resource-id":   serv.ID,
			"chunks.cloud/resource-type": "minigame-server",
			"chunks.cloud/ingest-logs":   "true",

			"app.kubernetes.io/managed-by": "chunks.cloud",
		}
	)

	clientset, ok := w.clusterSet[serv.Cluster.Name]
	if !ok {
		return fmt.Errorf("cluster %s not found in cluster set", serv.Cluster.Name)
	}

	kubeSvc := kube.NewClient(clientset, w.namespace, w.imagePullSecretName)

	createJobArgs := kube.CreateJobArgs{
		Name:                                  serv.Name,
		ServerImage:                           imgURL,
		Labels:                                labels,
		SupervisorEmptyServerTimeout:          w.supervisorEmptyServerTimeout,
		SupervisorPlayerMonUnreachableTimeout: w.supervisorPlayerMonUnreachableTimeout,
		SupervisorImage:                       serv.Flavor.SupervisorImage,
	}

	if err := kubeSvc.CreateJob(ctx, createJobArgs); err != nil {
		return fmt.Errorf("create job: %w", err)
	}

	svc, err := kubeSvc.CreateNodePortService(ctx, serv.ID, labels, 25565, map[string]string{
		"chunks.cloud/project-id":  "01a2d698-2692-73f0-a2b7-d5a3bf7bfa7c", // PLACEHOLDER
		"chunks.cloud/resource-id": serv.ID,
	})
	if err != nil {
		return fmt.Errorf("create node port: %w", err)
	}

	var pod corev1.Pod
	err = eventually.Run(ctx, w.podPollTimeout, 200*time.Millisecond, func(eCtx context.Context) error {
		pods, err := kubeSvc.PodByLabels(eCtx, map[string]string{
			"chunks.cloud/resource-id": serv.ID,
		})
		if err != nil {
			return fmt.Errorf("get pods: %w", err)
		}

		if len(pods.Items) == 0 {
			return fmt.Errorf("no pod found")
		}

		pod = pods.Items[0]

		// container statuses are not instantly available,
		// so backoff until they are.
		if len(pod.Status.ContainerStatuses) == 0 {
			return fmt.Errorf("no container statuses")
		}

		for _, cs := range pod.Status.ContainerStatuses {
			if cs.Ready {
				continue
			}
			w.logger.DebugContext(
				ctx,
				"container not ready",
				"pod_name", pod.Name,
				"container_name", cs.Name,
			)
			return fmt.Errorf("container %s not ready", cs.Name)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("eventually: %w", err)
	}

	if pod.Status.Phase == corev1.PodFailed {
		w.logger.ErrorContext(
			ctx,
			"canceling job, because pod is in failed state",
			"server_id", serv.ID,
			"pod_name", pod.Name,
		)
		if _, err := w.serverRepo.UpdateMinigameServer(ctx, server.UpdateMinigameServerDBArgs{
			ID:        serv.ID,
			State:     new(server.ServerStateError),
			UpdatedAt: time.Now(),
		}, nil); err != nil {
			return fmt.Errorf("update state: %w", err)
		}

		return river.JobCancel(fmt.Errorf("pod in failed state"))
	}

	w.logger.InfoContext(
		ctx,
		"pod found for minigame server",
		"pod_name", pod.Name,
		"namespace", pod.Namespace,
		"server_id", serv.ID,
		"cluster_name", serv.Cluster.Name,
	)

	err = eventually.Run(ctx, w.logTailTimeout, 200*time.Millisecond, func(eCtx context.Context) error {
		stream, err := kubeSvc.TailLogs(eCtx, pod.Name, "supervisor")
		if err != nil {
			return fmt.Errorf("tail logs: %w", err)
		}

		defer stream.Close()
		paperServerReadyRegex := regexp.MustCompile(`Done \(\d+\.\d+s\)! For help, type \\"help\\"`)

		r := server.NewLogWatcher(stream, paperServerReadyRegex)

		if err := r.Run(eCtx); err != nil {
			return fmt.Errorf("log watcher: %w", err)
		}

		return nil
	})
	if err != nil {
		return fmt.Errorf("watch logs: %w", err)
	}

	w.logger.InfoContext(ctx, "minigame server ready", "server_id", serv.ID)

	if _, err := w.serverRepo.UpdateMinigameServer(ctx, server.UpdateMinigameServerDBArgs{
		ID:        serv.ID,
		State:     new(server.ServerStateRunning),
		UpdatedAt: time.Now(),
		Network: &server.Network{
			Port: uint16(svc.Spec.Ports[0].NodePort),
			Addr: serv.Cluster.DataPlaneAddr,
		},
	}, nil); err != nil {
		return fmt.Errorf("update state: %w", err)
	}

	return nil
}
