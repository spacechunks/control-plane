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

package image

import (
	"context"
	"time"

	"github.com/spacechunks/control-plane/internal/queue"
)

type CreateImageDBArgs struct {
	ID        string
	Name      string
	Labels    map[string]string
	State     State
	CreatedAt time.Time
	UpdatedAt time.Time
}

type UpdateImageArgs struct {
	ID         string
	State      *State
	UploadedAt *time.Time
	PushedAt   *time.Time
	UpdatedAt  time.Time
}

type Repository interface {
	CreateImage(ctx context.Context, args CreateImageDBArgs) (Image, error)
	DeleteImage(ctx context.Context, id string) (Image, error)
	ListImages(ctx context.Context) ([]Image, error)
	GetImage(ctx context.Context, id string) (Image, error)
	UpdateImage(ctx context.Context, args UpdateImageArgs, jobCfg *queue.JobInsertConfig) (Image, error)
	ServersByImage(ctx context.Context, imageID string) ([]string, error)
}
