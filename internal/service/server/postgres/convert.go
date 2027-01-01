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
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spacechunks/control-plane/internal/service/server/flavor"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/postgres/query"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func toDomainServer(r minigameServerRelationsRow) (server.Minigame, error) {
	var labels map[string]string
	if err := json.Unmarshal(r.Server.Labels, &labels); err != nil {
		return server.Minigame{}, fmt.Errorf("unmarshal server labels: %w", err)
	}

	img, err := toDomainImage(r.Image)
	if err != nil {
		return server.Minigame{}, fmt.Errorf("image: %w", err)
	}

	ret := server.Minigame{
		ID:        r.Server.ID,
		Name:      r.Server.Name,
		Labels:    labels,
		State:     server.ServerState(strings.ToLower(string(r.Server.State))),
		Image:     img,
		Flavor:    toDomainFlavor(r.Flavor),
		CreatedAt: r.Server.CreatedAt.UTC(),
		UpdatedAt: r.Server.UpdatedAt.UTC(),
		Cluster: kube.Cluster{
			ID:            r.Cluster.ID,
			Name:          r.Cluster.Name,
			Slots:         r.Cluster.Slots,
			DataPlaneAddr: r.Cluster.DataPlaneAddress,
			CreatedAt:     r.Cluster.CreatedAt,
			UpdateAt:      r.Cluster.UpdatedAt,
		},
	}

	if r.Server.Address != nil {
		ret.Network = &server.Network{
			Addr: *r.Server.Address,
			Port: uint16(r.Server.Port.Int32),
		}
	}

	return ret, nil
}

func toDomainImage(img query.Image) (image.Image, error) {
	var labels map[string]string
	if err := json.Unmarshal(img.Labels, &labels); err != nil {
		return image.Image{}, fmt.Errorf("unmarshal labels: %w", err)
	}

	return image.Image{
		ID:         img.ID,
		Name:       img.Name,
		Labels:     labels,
		State:      image.State(strings.ToLower(string(img.State))),
		UploadedAt: img.UploadedAt,
		PushedAt:   img.PushedAt,
		CreatedAt:  img.CreatedAt,
		UpdatedAt:  img.UpdatedAt,
	}, nil
}

func toDomainFlavor(f query.Flavor) flavor.Flavor {
	return flavor.Flavor{
		ID:              f.ID,
		Name:            f.Name,
		Description:     f.Description,
		Memory:          f.Memory,
		CPU:             f.Cpu,
		Arch:            flavor.Arch(strings.ToLower(string(f.Arch))),
		SupervisorImage: f.SupervisorImage,
		CreatedAt:       f.CreatedAt,
		UpdatedAt:       f.UpdatedAt,
	}
}
