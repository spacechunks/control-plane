package flavor

import "time"

type Arch string

func (a Arch) String() string {
	return string(a)
}

const (
	ArchAMD64 Arch = "amd64"
	ArchARM64 Arch = "arm64"
)

type Flavor struct {
	ID              string
	Name            string
	Description     *string
	Memory          string
	CPU             float32
	Arch            Arch
	SupervisorImage string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
