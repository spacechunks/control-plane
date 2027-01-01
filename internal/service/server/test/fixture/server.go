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

	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func Server(mod ...func(s *server.Minigame)) server.Minigame {
	s := server.Minigame{
		ID:     "019532bb-2bd3-73ea-afc2-99f368a3eb97",
		Name:   "test-server",
		Image:  Image(),
		Flavor: Flavor(),
		Labels: map[string]string{"k": "v"},
		Network: &server.Network{
			Addr: "example.com",
			Port: 25565,
		},
		State:     server.ServerStateRunning,
		CreatedAt: time.Date(2025, 2, 23, 13, 12, 15, 0, time.UTC),
		UpdatedAt: time.Date(2025, 2, 28, 10, 26, 0, 0, time.UTC),
		Cluster:   Cluster(),
	}

	for _, fn := range mod {
		fn(&s)
	}

	return s
}
