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
	"github.com/spacechunks/control-plane/internal/service/server/kube"
)

func (db DB) BestCluster(ctx context.Context) (kube.Cluster, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return kube.Cluster{}, fmt.Errorf("queries: %w", err)
	}
	defer release()

	row, err := q.BestCluster(ctx)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return kube.Cluster{}, kube.ErrNoSlotsAvailable
		}
		return kube.Cluster{}, fmt.Errorf("best cluster: %w", err)
	}
	return kube.Cluster{
		ID:        row.ID,
		Name:      row.Name,
		Slots:     row.Slots,
		CreatedAt: row.CreatedAt,
		UpdateAt:  row.UpdatedAt,
	}, nil
}
