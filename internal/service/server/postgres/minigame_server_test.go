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
	"net/netip"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/spacechunks/control-plane/internal/service/server/test"
	"github.com/spacechunks/control-plane/internal/service/server/test/fixture"
	"github.com/stretchr/testify/require"
)

func TestCreateMinigameServer(t *testing.T) {
	t.Parallel()

	var (
		ctx      = context.Background()
		pg       = runDB(t)
		called   = false
		expected = fixture.Server(func(s *server.Minigame) {
			s.Network = nil
		})
	)

	test.InsertClusters(t, fixture.Cluster())
	test.InsertImages(t, expected.Image)
	test.InsertFlavors(t, expected.Flavor)

	args := server.CreateMinigameServerDBArgs{
		ID:        expected.ID,
		Name:      expected.Name,
		State:     expected.State,
		Labels:    expected.Labels,
		ClusterID: fixture.Cluster().ID,
		ImageID:   expected.Image.ID,
		FlavorID:  expected.Flavor.ID,
		CreatedAt: expected.CreatedAt,
		UpdatedAt: expected.UpdatedAt,
	}

	jobCfg := queue.JobInsertConfig{
		InsertOpts: nil,
		Args:       nil,
		Fn: func(
			ctx context.Context,
			tx pgx.Tx,
			args river.JobArgs,
			opts *river.InsertOpts,
		) (*rivertype.JobInsertResult, error) {
			called = true
			return nil, nil
		},
	}

	actual, err := pg.CreateMinigameServer(ctx, args, &jobCfg)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual, cmpopts.EquateComparable(netip.Addr{})); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}

	require.True(t, called)
}

func TestMinigameServerByID(t *testing.T) {
	t.Parallel()

	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Server()
	)

	test.InsertClusters(t, fixture.Cluster())
	test.InsertImages(t, expected.Image)
	test.InsertFlavors(t, expected.Flavor)
	test.InsertServers(t, expected)

	actual, err := pg.MinigameServerByID(ctx, expected.ID)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual, cmpopts.EquateComparable(netip.Addr{})); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestUpdateMinigameServer(t *testing.T) {
	now := time.Now()
	tc := []struct {
		name     string
		args     server.UpdateMinigameServerDBArgs
		expected server.Minigame
	}{
		{
			name: "update network",
			args: server.UpdateMinigameServerDBArgs{
				ID: fixture.Server().ID,
				Network: &server.Network{
					Addr: "new",
					Port: 1337,
				},
				UpdatedAt: now,
			},
			expected: fixture.Server(func(s *server.Minigame) {
				s.Network = &server.Network{
					Addr: "new",
					Port: 1337,
				}
				s.UpdatedAt = now
			}),
		},
		{
			name: "update state",
			args: server.UpdateMinigameServerDBArgs{
				ID:        fixture.Server().ID,
				State:     new(server.ServerStateDeleting),
				UpdatedAt: now,
			},
			expected: fixture.Server(func(s *server.Minigame) {
				s.State = server.ServerStateDeleting
				s.UpdatedAt = now
			}),
		},
		{
			name: "update all",
			args: server.UpdateMinigameServerDBArgs{
				ID: fixture.Server().ID,
				Network: &server.Network{
					Addr: "new",
					Port: 1337,
				},
				State:     new(server.ServerStateDeleting),
				UpdatedAt: now,
			},
			expected: fixture.Server(func(s *server.Minigame) {
				s.Network = &server.Network{
					Addr: "new",
					Port: 1337,
				}
				s.State = server.ServerStateDeleting
				s.UpdatedAt = now
			}),
		},
	}
	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var (
				ctx    = context.Background()
				pg     = runDB(t)
				called = false
			)

			test.InsertClusters(t, fixture.Cluster())
			test.InsertImages(t, fixture.Image())
			test.InsertFlavors(t, fixture.Flavor())
			test.InsertServers(t, fixture.Server())

			jobCfg := queue.JobInsertConfig{
				InsertOpts: nil,
				Args:       nil,
				Fn: func(
					ctx context.Context,
					tx pgx.Tx,
					args river.JobArgs,
					opts *river.InsertOpts,
				) (*rivertype.JobInsertResult, error) {
					called = true
					return nil, nil
				},
			}

			actual, err := pg.UpdateMinigameServer(ctx, tt.args, &jobCfg)
			require.NoError(t, err)

			require.True(t, called)

			if d := cmp.Diff(tt.expected, actual, cmpopts.EquateComparable(netip.Addr{})); d != "" {
				t.Fatalf("mismatch (-want +got):\n%s", d)
			}
		})
	}
}

func TestDeleteMinigameServer(t *testing.T) {
	t.Parallel()
	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Server()
	)

	test.InsertClusters(t, fixture.Cluster())
	test.InsertImages(t, fixture.Image())
	test.InsertFlavors(t, fixture.Flavor())
	test.InsertServers(t, expected)

	actual, err := pg.DeleteMinigameServer(ctx, expected.ID)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual, cmpopts.EquateComparable(netip.Addr{})); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}

	_, err = pg.MinigameServerByID(ctx, expected.ID)
	require.ErrorIs(t, err, server.ErrServerNotFound)
}
