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

package fixture

import (
	"time"

	"github.com/spacechunks/control-plane/internal/service/server/kube"
)

func Cluster(mod ...func(c *kube.Cluster)) kube.Cluster {
	c := kube.Cluster{
		ID:            "f54991c4-8441-4232-a320-3d5e36f52b2d",
		Name:          "test-cluster",
		Slots:         10,
		DataPlaneAddr: "example.com",
		CreatedAt:     time.Date(2026, 2, 28, 10, 26, 0, 0, time.UTC),
		UpdateAt:      time.Date(2027, 2, 28, 10, 26, 0, 0, time.UTC),
	}

	for _, fn := range mod {
		fn(&c)
	}

	return c
}
