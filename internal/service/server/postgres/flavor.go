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
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/spacechunks/control-plane/internal/service/server/flavor"
)

func (db DB) ListFlavors(ctx context.Context) ([]flavor.Flavor, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return nil, fmt.Errorf("queries: %w", err)
	}
	defer release()

	flavors, err := q.ListFlavors(ctx)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}

	ret := make([]flavor.Flavor, 0, len(flavors))
	for _, f := range flavors {
		ret = append(ret, toDomainFlavor(f))
	}

	return ret, nil
}

func (db DB) FlavorByID(ctx context.Context, id string) (flavor.Flavor, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return flavor.Flavor{}, fmt.Errorf("queries: %w", err)
	}
	defer release()

	f, err := q.FlavorByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return flavor.Flavor{}, flavor.ErrFlavorNotFound
		}
		return flavor.Flavor{}, fmt.Errorf("flavor by id: %w", err)
	}

	return toDomainFlavor(f), nil
}
