package fixture

import (
	"time"

	"github.com/spacechunks/control-plane/internal/service/server/flavor"
)

func Flavor(mod ...func(f *flavor.Flavor)) flavor.Flavor {
	descr := "test flavor"
	f := flavor.Flavor{
		ID:              "7c2f7d36-7ec0-4f1b-9b0d-1b4b6a1a7b3e",
		Name:            "test-flavor",
		Description:     &descr,
		Memory:          "1GiB",
		CPU:             1,
		Arch:            flavor.ArchAMD64,
		SupervisorImage: "example.com/supervisor:latest",
		CreatedAt:       time.Date(2026, 2, 28, 10, 26, 0, 0, time.UTC),
		UpdatedAt:       time.Date(2027, 2, 28, 10, 26, 0, 0, time.UTC),
	}

	for _, fn := range mod {
		fn(&f)
	}

	return f
}
