package codec

import (
	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func ServerToTransport(s server.Server) serverv1alpha1.Server {
	ret := serverv1alpha1.Server{
		Id:     s.ID,
		Name:   s.Name,
		Labels: new(s.Labels),
		State:  serverv1alpha1.ServerState(s.State),
		Type:   serverv1alpha1.ServerType(s.Type),
	}

	if s.Network != nil {
		ret.Network = &serverv1alpha1.ServerNetwork{
			Address: s.Network.Addr,
			Port:    int(s.Network.Port),
		}
	}

	return ret
}
