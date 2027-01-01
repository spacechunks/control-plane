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

package codec

import (
	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func MinigameServerToTransport(s server.Minigame) serverv1alpha1.MinigameServer {
	ret := serverv1alpha1.MinigameServer{
		Id:       s.ID,
		Name:     s.Name,
		ImageId:  s.Image.ID,
		FlavorId: s.Flavor.ID,
		State:    serverv1alpha1.ServerState(s.State),
	}

	if len(s.Labels) > 0 {
		ret.Labels = new(s.Labels)
	}

	if s.Network != nil {
		ret.Network = &serverv1alpha1.ServerNetwork{
			Address: s.Network.Addr,
			Port:    int(s.Network.Port),
		}
	}

	return ret
}
