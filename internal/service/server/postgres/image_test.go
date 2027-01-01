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
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/spacechunks/control-plane/internal/service/server/test"
	"github.com/spacechunks/control-plane/internal/service/server/test/fixture"
	"github.com/stretchr/testify/require"
)

func TestCreateImage(t *testing.T) {
	t.Parallel()

	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Image()
	)

	args := image.CreateImageDBArgs{
		ID:        expected.ID,
		Name:      expected.Name,
		Labels:    expected.Labels,
		State:     expected.State,
		CreatedAt: expected.CreatedAt,
		UpdatedAt: expected.UpdatedAt,
	}

	actual, err := pg.CreateImage(ctx, args)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestGetImage(t *testing.T) {
	t.Parallel()

	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Image()
	)

	test.InsertImages(t, expected)

	actual, err := pg.GetImage(ctx, expected.ID)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestListImages(t *testing.T) {
	t.Parallel()

	var (
		ctx  = context.Background()
		pg   = runDB(t)
		img1 = fixture.Image(func(i *image.Image) {
			i.ID = "22bf2929-8e34-4d52-baea-ee15290220d9"
			i.CreatedAt = time.Date(2026, 2, 28, 10, 26, 0, 0, time.UTC)
		})
		img2 = fixture.Image(func(i *image.Image) {
			i.ID = "aa4fe36e-cf69-45f6-9f82-8e6a4e3bda69"
			i.Name = "test-img-2"
			i.CreatedAt = time.Date(2026, 3, 1, 10, 26, 0, 0, time.UTC)
		})
		// img2 was created after img1, so it is expected to be listed first.
		expected = []image.Image{img2, img1}
	)

	test.InsertImages(t, img1, img2)

	actual, err := pg.ListImages(ctx)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestListImagesEmpty(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
	)

	actual, err := pg.ListImages(ctx)
	require.NoError(t, err)
	require.Empty(t, actual)
}

func TestUpdateImage(t *testing.T) {
	now := time.Now()
	tc := []struct {
		name     string
		args     image.UpdateImageArgs
		expected image.Image
	}{
		{
			name: "update state",
			args: image.UpdateImageArgs{
				ID:        fixture.Image().ID,
				State:     new(image.StateCreated),
				UpdatedAt: now,
			},
			expected: fixture.Image(func(i *image.Image) {
				i.State = image.StateCreated
				i.UpdatedAt = now
			}),
		},
		{
			name: "update uploaded_at",
			args: image.UpdateImageArgs{
				ID:         fixture.Image().ID,
				UploadedAt: &now,
				UpdatedAt:  now,
			},
			expected: fixture.Image(func(i *image.Image) {
				i.UploadedAt = &now
				i.UpdatedAt = now
			}),
		},
		{
			name: "update pushed_at",
			args: image.UpdateImageArgs{
				ID:        fixture.Image().ID,
				PushedAt:  &now,
				UpdatedAt: now,
			},
			expected: fixture.Image(func(i *image.Image) {
				i.PushedAt = &now
				i.UpdatedAt = now
			}),
		},
	}
	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var (
				ctx = context.Background()
				pg  = runDB(t)
			)

			test.InsertImages(t, fixture.Image())

			actual, err := pg.UpdateImage(ctx, tt.args, nil)
			require.NoError(t, err)

			if d := cmp.Diff(tt.expected, actual); d != "" {
				t.Fatalf("mismatch (-want +got):\n%s", d)
			}
		})
	}
}

func TestDeleteImage(t *testing.T) {
	t.Parallel()

	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Image()
	)

	test.InsertImages(t, expected)

	actual, err := pg.DeleteImage(ctx, expected.ID)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}

	_, err = pg.GetImage(ctx, expected.ID)
	require.ErrorIs(t, err, image.ErrImageNotFound)
}

func TestDeleteImageNotFound(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
	)

	_, err := pg.DeleteImage(ctx, fixture.Image().ID)
	require.ErrorIs(t, err, image.ErrImageNotFound)
}

func TestServersByImage(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
		img = fixture.Image()
	)

	test.InsertClusters(t, fixture.Cluster())
	test.InsertImages(t, img)
	test.InsertFlavors(t, fixture.Flavor())
	test.InsertServers(t, fixture.Server(func(s *server.Minigame) {
		s.Image = img
	}))

	ids, err := pg.ServersByImage(ctx, img.ID)
	require.NoError(t, err)
	require.Equal(t, []string{fixture.Server().ID}, ids)
}

func TestServersByImageNone(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
		img = fixture.Image()
	)

	test.InsertImages(t, img)

	ids, err := pg.ServersByImage(ctx, img.ID)
	require.NoError(t, err)
	require.Empty(t, ids)
}
