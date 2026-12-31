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
