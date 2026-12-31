package flavor

import "context"

type Repository interface {
	ListFlavors(ctx context.Context) ([]Flavor, error)
	FlavorByID(ctx context.Context, id string) (Flavor, error)
}
