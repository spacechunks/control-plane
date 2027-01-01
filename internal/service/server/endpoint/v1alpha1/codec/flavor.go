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
	"github.com/google/uuid"
	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/flavor"
)

func FlavorToTransport(f flavor.Flavor) serverv1alpha1.Flavor {
	return serverv1alpha1.Flavor{
		Id:          uuid.MustParse(f.ID),
		Name:        f.Name,
		Description: f.Description,
		Memory:      f.Memory,
		Cpu:         f.CPU,
		Arch:        serverv1alpha1.FlavorArch(f.Arch),
	}
}
