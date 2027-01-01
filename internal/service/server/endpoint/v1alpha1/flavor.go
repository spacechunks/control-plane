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

package v1alpha1

import (
	"context"

	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/endpoint/v1alpha1/codec"
)

func (s Handler) ListFlavors(
	ctx context.Context,
	req serverv1alpha1.ListFlavorsRequestObject,
) (serverv1alpha1.ListFlavorsResponseObject, error) {
	flavors, err := s.flavorService.ListFlavors(ctx)
	if err != nil {
		return nil, err
	}

	ret := make([]serverv1alpha1.Flavor, 0, len(flavors))
	for _, f := range flavors {
		ret = append(ret, codec.FlavorToTransport(f))
	}

	return serverv1alpha1.ListFlavors200JSONResponse{
		Flavors: ret,
	}, nil
}

func (s Handler) GetFlavors(
	ctx context.Context,
	req serverv1alpha1.GetFlavorsRequestObject,
) (serverv1alpha1.GetFlavorsResponseObject, error) {
	f, err := s.flavorService.FlavorByID(ctx, req.Id.String())
	if err != nil {
		return nil, err
	}

	return serverv1alpha1.GetFlavors200JSONResponse{
		Flavor: codec.FlavorToTransport(f),
	}, nil
}
