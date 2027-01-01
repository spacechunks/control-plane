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

package v1alpha1

import (
	"context"
	"fmt"
	"uuid"

	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/ptr"
	"github.com/spacechunks/control-plane/internal/service/server/endpoint/v1alpha1/codec"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func (s Handler) ListMinigameServers(
	ctx context.Context,
	req serverv1alpha1.ListMinigameServersRequestObject,
) (serverv1alpha1.ListMinigameServersResponseObject, error) {
	//TODO implement me
	panic("implement me")
}

func (s Handler) CreateMinigameServer(
	ctx context.Context,
	req serverv1alpha1.CreateMinigameServerRequestObject,
) (serverv1alpha1.CreateMinigameServerResponseObject, error) {
	args := server.CreateMinigameServerArgs{
		Name:     req.Body.Name,
		Labels:   ptr.Deref(req.Body.Labels),
		ImageID:  req.Body.ImageId,
		FlavorID: req.Body.FlavorId,
	}

	serv, err := s.serverService.CreateMinigameServer(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("minigame server: %w", err)
	}

	return serverv1alpha1.CreateMinigameServer202JSONResponse{
		Job: serverv1alpha1.Job{
			Id:         uuid.NewV7().String(),
			ResourceId: serv.ID,
			State:      serverv1alpha1.JobStateRunning,
		},
	}, nil
}

func (s Handler) DeleteMinigameServer(
	ctx context.Context,
	req serverv1alpha1.DeleteMinigameServerRequestObject,
) (serverv1alpha1.DeleteMinigameServerResponseObject, error) {
	serv, err := s.serverService.DeleteMinigameServer(ctx, req.Id)
	if err != nil {
		return nil, fmt.Errorf("minigame server: %w", err)
	}

	return serverv1alpha1.DeleteMinigameServer202JSONResponse{
		Job: serverv1alpha1.Job{
			Id:         uuid.NewV7().String(),
			ResourceId: serv.ID,
			State:      serverv1alpha1.JobStateRunning,
		},
	}, nil
}

func (s Handler) GetMinigameServer(
	ctx context.Context,
	req serverv1alpha1.GetMinigameServerRequestObject,
) (serverv1alpha1.GetMinigameServerResponseObject, error) {
	serv, err := s.serverService.MinigameServerByID(ctx, req.Id)
	if err != nil {
		return nil, fmt.Errorf("by id: %w", err)
	}

	return serverv1alpha1.GetMinigameServer200JSONResponse{
		MinigameServer: codec.MinigameServerToTransport(serv),
	}, nil
}
