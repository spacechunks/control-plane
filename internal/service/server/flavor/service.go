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
