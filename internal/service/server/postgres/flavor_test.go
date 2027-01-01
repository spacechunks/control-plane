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
	"github.com/spacechunks/control-plane/internal/service/server/flavor"
	"github.com/spacechunks/control-plane/internal/service/server/test"
	"github.com/spacechunks/control-plane/internal/service/server/test/fixture"
	"github.com/stretchr/testify/require"
)

func TestListFlavors(t *testing.T) {
	t.Parallel()

	var (
		ctx  = context.Background()
		pg   = runDB(t)
		fla1 = fixture.Flavor(func(f *flavor.Flavor) {
			f.ID = "7c2f7d36-7ec0-4f1b-9b0d-1b4b6a1a7b3e"
			f.CreatedAt = time.Date(2026, 2, 28, 10, 26, 0, 0, time.UTC)
		})
		fla2 = fixture.Flavor(func(f *flavor.Flavor) {
			f.ID = "9f3e7a2a-1c3f-4e7f-8b0c-5f2a6b7c8d9e"
			f.Name = "test-flavor-2"
			f.CreatedAt = time.Date(2026, 3, 1, 10, 26, 0, 0, time.UTC)
		})
		// fla2 was created after fla1, so it is expected to be listed first.
		expected = []flavor.Flavor{fla2, fla1}
	)

	test.InsertFlavors(t, fla1, fla2)

	actual, err := pg.ListFlavors(ctx)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestListFlavorsEmpty(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
	)

	actual, err := pg.ListFlavors(ctx)
	require.NoError(t, err)
	require.Empty(t, actual)
}

func TestFlavorByID(t *testing.T) {
	t.Parallel()

	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Flavor()
	)

	test.InsertFlavors(t, expected)

	actual, err := pg.FlavorByID(ctx, expected.ID)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestFlavorByIDNotFound(t *testing.T) {
	t.Parallel()

	var (
		ctx = context.Background()
		pg  = runDB(t)
	)

	_, err := pg.FlavorByID(ctx, fixture.Flavor().ID)
	require.ErrorIs(t, err, flavor.ErrFlavorNotFound)
}
