package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/spacechunks/control-plane/internal/service/server/flavor"
)

func (db DB) ListFlavors(ctx context.Context) ([]flavor.Flavor, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return nil, fmt.Errorf("queries: %w", err)
	}
	defer release()

	flavors, err := q.ListFlavors(ctx)
	if err != nil {
		return nil, fmt.Errorf("list: %w", err)
	}

	ret := make([]flavor.Flavor, 0, len(flavors))
	for _, f := range flavors {
		ret = append(ret, toDomainFlavor(f))
	}

	return ret, nil
}

func (db DB) FlavorByID(ctx context.Context, id string) (flavor.Flavor, error) {
	release, q, err := db.queries(ctx)
	if err != nil {
		return flavor.Flavor{}, fmt.Errorf("queries: %w", err)
	}
	defer release()

	f, err := q.FlavorByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return flavor.Flavor{}, flavor.ErrFlavorNotFound
		}
		return flavor.Flavor{}, fmt.Errorf("flavor by id: %w", err)
	}

	return toDomainFlavor(f), nil
}
