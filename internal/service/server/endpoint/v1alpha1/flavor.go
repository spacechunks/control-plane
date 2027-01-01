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
