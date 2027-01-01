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

package kube

import (
	"context"
	"time"

	apierr "github.com/spacechunks/control-plane/internal/error"
)

var ErrNoSlotsAvailable = apierr.ResourceExhausted("no cluster available that can host the server")

type Cluster struct {
	ID            string
	Name          string
	Slots         int32
	DataPlaneAddr string
	CreatedAt     time.Time
	UpdateAt      time.Time
}

type ClusterRepository interface {
	BestCluster(ctx context.Context) (Cluster, error)
}
