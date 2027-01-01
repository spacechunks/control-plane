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

package test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spacechunks/control-plane/internal/service/server/flavor"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	testdb "github.com/spacechunks/control-plane/internal/test/db"
	"github.com/stretchr/testify/require"
)

func InsertServers(t *testing.T, servers ...server.Minigame) {
	var (
		ctx = context.Background()
		q   = `
INSERT INTO minigame_server
    (id, name, state, labels, created_at, updated_at, cluster_id, image_id, flavor_id)
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8, $9);
`
		conn = testdb.New(t)
	)

	for _, s := range servers {
		_, err := conn.Exec(
			ctx,
			q,
			s.ID,
			s.Name,
			strings.ToUpper(s.State.String()),
			s.Labels,
			s.CreatedAt,
			s.UpdatedAt,
			s.Cluster.ID,
			s.Image.ID,
			s.Flavor.ID,
		)
		require.NoError(t, err)

		if s.Network != nil {
			_, err := conn.Exec(
				ctx,
				"UPDATE minigame_server SET address = $1, port = $2 WHERE id = $3",
				s.Network.Addr,
				s.Network.Port,
				s.ID,
			)
			require.NoError(t, err)
		}
	}
}

func InsertImages(t *testing.T, images ...image.Image) {
	var (
		ctx = context.Background()
		q   = `
INSERT INTO image
    (id, name, labels, state, uploaded_at, pushed_at, created_at, updated_at)
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8);
`
		conn = testdb.New(t)
	)

	for _, img := range images {
		labels, err := json.Marshal(img.Labels)
		require.NoError(t, err)

		_, err = conn.Exec(
			ctx,
			q,
			img.ID,
			img.Name,
			labels,
			strings.ToUpper(img.State.String()),
			img.UploadedAt,
			img.PushedAt,
			img.CreatedAt,
			img.UpdatedAt,
		)
		require.NoError(t, err)
	}
}

func InsertFlavors(t *testing.T, flavors ...flavor.Flavor) {
	var (
		ctx = context.Background()
		q   = `
INSERT INTO flavor
    (id, name, description, memory, cpu, arch, supervisor_image, created_at, updated_at)
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8, $9);
`
		conn = testdb.New(t)
	)

	for _, f := range flavors {
		_, err := conn.Exec(
			ctx,
			q,
			f.ID,
			f.Name,
			f.Description,
			f.Memory,
			f.CPU,
			strings.ToUpper(f.Arch.String()),
			f.SupervisorImage,
			f.CreatedAt,
			f.UpdatedAt,
		)
		require.NoError(t, err)
	}
}

func InsertClusters(t *testing.T, clusters ...kube.Cluster) {
	var (
		ctx = context.Background()
		q   = `
			INSERT INTO cluster (id, name, slots, data_plane_address, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6)
`
		conn = testdb.New(t)
	)

	for _, c := range clusters {
		_, err := conn.Exec(ctx, q, c.ID, c.Name, c.Slots, c.DataPlaneAddr, c.CreatedAt, c.UpdateAt)
		require.NoError(t, err)
	}
}
