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

package kube

import (
	"encoding/json"
	"fmt"

	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

type ClusterSet map[string]*kubernetes.Clientset

func (s *ClusterSet) UnmarshalText(text []byte) error {
	return s.UnmarshalJSON(text)
}

func (s *ClusterSet) UnmarshalJSON(data []byte) error {
	var raw map[string]string
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("expected an object of cluster name -> kubeconfig string: %w", err)
	}

	out := make(ClusterSet, len(raw))
	for name, kubeconfig := range raw {
		if name == "" {
			return fmt.Errorf("cluster name must not be empty")
		}

		if kubeconfig == "" {
			return fmt.Errorf("ClusterSet: cluster %q: kubeconfig must not be empty", name)
		}

		cfg, err := clientcmd.RESTConfigFromKubeConfig([]byte(kubeconfig))
		if err != nil {
			return fmt.Errorf("cluster %s: parsing kubeconfig: %w", name, err)
		}

		cs, err := kubernetes.NewForConfig(cfg)
		if err != nil {
			return fmt.Errorf("cluster %s: creating clientset: %w", name, err)
		}
		out[name] = cs
	}

	*s = out
	return nil
}
