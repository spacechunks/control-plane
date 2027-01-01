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
	"errors"
	"log/slog"

	"github.com/spacechunks/control-plane/internal/service/server/kube"
	corev1 "k8s.io/api/core/v1"
)

type PodDeletionListener struct {
	logger        *slog.Logger
	serverService Service
	clusterSet    kube.ClusterSet
	namespace     string
	informers     []*kube.Informer
}

func NewPodDeletionListener(
	logger *slog.Logger,
	serverService Service,
	clusterSet kube.ClusterSet,
	namespace string,
) *PodDeletionListener {
	return &PodDeletionListener{
		logger:        logger,
		serverService: serverService,
		clusterSet:    clusterSet,
		namespace:     namespace,
	}
}

func (l *PodDeletionListener) Start(ctx context.Context) error {
	informers := make([]*kube.Informer, 0, len(l.clusterSet))

	for clusterName, set := range l.clusterSet {
		i := kube.NewInformer(set, l.namespace, map[string]string{
			"app.kubernetes.io/managed-by": "chunks.cloud",
		})

		i.AddPodDeleteHandler(func(pod *corev1.Pod) {
			l.podDeleteHandler(clusterName, pod)
		})

		i.AddContainerExitHandler(func(pod *corev1.Pod) {
			l.podDeleteHandler(clusterName, pod)
		})

		informers = append(informers, i)

		if err := i.Start(ctx); err != nil {
			return err
		}
	}

	l.informers = informers

	return nil
}

func (l *PodDeletionListener) Stop() {
	for _, i := range l.informers {
		i.Stop()
	}
}

func (l *PodDeletionListener) podDeleteHandler(clusterName string, pod *corev1.Pod) {
	ctx := context.Background()

	id, ok := pod.Labels["server.chunks.cloud/minigame-server-id"]
	if !ok {
		l.logger.ErrorContext(
			ctx,
			"pod label server.chunks.cloud/minigame-server-id not found",
			"cluster_name", clusterName,
			"pod_name", pod.Name,
			"namespace", pod.Namespace,
		)
		return
	}

	l.logger.InfoContext(ctx, "deleting server", "server_id", id)

	// FIXME: right now this thing has a big flaw: if this call errors, the pod is gone, but the db entry is still
	//        present. right now, we don't care about this, but this might need fixing at some point.
	if _, err := l.serverService.DeleteMinigameServer(ctx, id); err != nil {
		if errors.Is(err, ErrServerNotFound) {
			return
		}

		l.logger.ErrorContext(
			ctx,
			"failed to delete server",
			"err", err,
			"server_id", id,
		)
	}
}
