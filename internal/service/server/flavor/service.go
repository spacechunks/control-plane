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

package flavor

import "context"

type Service interface {
	ListFlavors(ctx context.Context) ([]Flavor, error)
	FlavorByID(ctx context.Context, id string) (Flavor, error)
}

type Backend struct {
	flavorRepo Repository
}

func NewService(flavorRepo Repository) *Backend {
	return &Backend{
		flavorRepo: flavorRepo,
	}
}

func (b Backend) ListFlavors(ctx context.Context) ([]Flavor, error) {
	return b.flavorRepo.ListFlavors(ctx)
}

func (b Backend) FlavorByID(ctx context.Context, id string) (Flavor, error) {
	return b.flavorRepo.FlavorByID(ctx, id)
}
