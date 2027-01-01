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

package server

import (
	"context"
	"time"

	"github.com/spacechunks/control-plane/internal/queue"
)

type CreateMinigameServerDBArgs struct {
	ID        string
	Name      string
	Labels    map[string]string
	State     ServerState
	ClusterID string
	ImageID   string
	FlavorID  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UpdateMinigameServerDBArgs struct {
	ID        string
	State     *ServerState
	Network   *Network
	UpdatedAt time.Time
}

type MinigameRepository interface {
	CreateMinigameServer(
		ctx context.Context,
		args CreateMinigameServerDBArgs,
		jobCfg *queue.JobInsertConfig,
	) (Minigame, error)
	MinigameServerByID(ctx context.Context, id string) (Minigame, error)
	UpdateMinigameServer(
		ctx context.Context,
		args UpdateMinigameServerDBArgs,
		jobCfg *queue.JobInsertConfig,
	) (Minigame, error)
	DeleteMinigameServer(ctx context.Context, id string) (Minigame, error)
}
