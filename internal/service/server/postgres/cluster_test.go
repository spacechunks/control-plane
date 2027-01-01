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

package postgres_test

import (
	"context"
	"testing"
	"uuid"

	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/spacechunks/control-plane/internal/service/server/test"
	"github.com/spacechunks/control-plane/internal/service/server/test/fixture"
	"github.com/stretchr/testify/require"
)

func TestBestClusterSelectsAndExhaustsSlots(t *testing.T) {
	var (
		ctx = context.Background()
		pg  = runDB(t)
		c1  = fixture.Cluster(func(c *kube.Cluster) {
			c.ID = uuid.New().String()
			c.Name = "c1"
			c.Slots = 1
		})
		c2 = fixture.Cluster(func(c *kube.Cluster) {
			c.ID = uuid.New().String()
			c.Name = "c2"
			c.Slots = 1
		})
	)

	test.InsertClusters(t, c1, c2)
	test.InsertImages(t, fixture.Image())
	test.InsertFlavors(t, fixture.Flavor())

	cluster1, err := pg.BestCluster(ctx)
	require.NoError(t, err)

	test.InsertServers(t, fixture.Server(func(s *server.Minigame) {
		s.ID = uuid.New().String()
		s.Name = "s1"
		s.Cluster = cluster1
	}))

	cluster2, err := pg.BestCluster(ctx)
	require.NoError(t, err)

	test.InsertServers(t, fixture.Server(func(s *server.Minigame) {
		s.ID = uuid.New().String()
		s.Name = "s2"
		s.Cluster = cluster2
	}))

	_, err = pg.BestCluster(ctx)
	require.ErrorIs(t, err, kube.ErrNoSlotsAvailable)
}
