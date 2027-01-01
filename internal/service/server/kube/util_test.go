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

package kube_test

import (
	"encoding/json"
	"testing"

	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/stretchr/testify/require"
)

func TestClusterSetUnmarshalJSON(t *testing.T) {
	data := `
{
  "dev": "apiVersion: v1\nkind: Config\nclusters:\n- name: dev\n  cluster:\n    server: https://dev.k8s.example.internal:6443\n    certificate-authority-data: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUJkekNDQVIyZ0F3SUJBZ0lVSzVnRUdRRERTdW9qNS9MRVVLZFRwQlU0VEZjd0NnWUlLb1pJemowRUF3SXcKRVRFUE1BMEdBMVVFQXd3R1pHVjJMV05oTUI0WERUSTJNVEV5TWpFMU1qYzBNRm9YRFRNMk1URXhPVEUxTWpjMApNRm93RVRFUE1BMEdBMVVFQXd3R1pHVjJMV05oTUZrd0V3WUhLb1pJemowQ0FRWUlLb1pJemowREFRY0RRZ0FFCldNOFBzTUJ2NVFNbUVvZFU5TXQwdTVVSWNzdS9NVjducDYxQjJEM05FSzNwQ085bWdCblJKdWY5OThmdC9EUC8KVHZrS29ENG9SbTlpQzEwdnB5VTNENk5UTUZFd0hRWURWUjBPQkJZRUZOZnZWMEhncUYvNFJPT0NEVHBHcUlHMQphbE1wTUI4R0ExVWRJd1FZTUJhQUZOZnZWMEhncUYvNFJPT0NEVHBHcUlHMWFsTXBNQThHQTFVZEV3RUIvd1FGCk1BTUJBZjh3Q2dZSUtvWkl6ajBFQXdJRFNBQXdSUUloQU50em9TNXhaVDV3WDJ2cDIxMGExMndaYWx2NGRpbkEKaEtUL0d6NFo2VFJ2QWlCbVpvZlNQdmhGNjBKb29wTEVGcDhqWFVVUHllcEp3cWM5YUZTQVRBclZpQT09Ci0tLS0tRU5EIENFUlRJRklDQVRFLS0tLS0K\nusers:\n- name: dev-admin\n  user:\n    token: dev-test-token-0123456789abcdef\ncontexts:\n- name: dev\n  context:\n    cluster: dev\n    user: dev-admin\n    namespace: default\ncurrent-context: dev\n",
  "prod": "apiVersion: v1\nkind: Config\nclusters:\n- name: prod\n  cluster:\n    server: https://prod.k8s.example.internal:6443\n    certificate-authority-data: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUJlRENDQVIrZ0F3SUJBZ0lVQklkcFE4bVhYOVEzQ2QwZHNnNnBQMDJycVBvd0NnWUlLb1pJemowRUF3SXcKRWpFUU1BNEdBMVVFQXd3SGNISnZaQzFqWVRBZUZ3MHlOakV4TWpJeE5USTNOREJhRncwek5qRXhNVGt4TlRJMwpOREJhTUJJeEVEQU9CZ05WQkFNTUIzQnliMlF0WTJFd1dUQVRCZ2NxaGtqT1BRSUJCZ2dxaGtqT1BRTUJCd05DCkFBUmd2Z2ZoOFd1YUJvSTZldFROUkV6OTlMZGZjUDlROUROV0g2THFwMDBYaHpuYWcyVnpVNjhRaUIyVW94ZHYKTHMrRS9WQVRXY0FJMy9JRjRnZ1VaVzJHbzFNd1VUQWRCZ05WSFE0RUZnUVV3cDRHL0UxaTNLQmVpd2pkcDdvbwptUU9qRGpVd0h3WURWUjBqQkJnd0ZvQVV3cDRHL0UxaTNLQmVpd2pkcDdvb21RT2pEalV3RHdZRFZSMFRBUUgvCkJBVXdBd0VCL3pBS0JnZ3Foa2pPUFFRREFnTkhBREJFQWlCYUtTdlhNdEVnajBwS0I0NWZjY0RLQ3kxaXJuOHoKMnl3ZFlHT3pvczZVa3dJZ1AraUxMcldYVmszR1ZVcXo5NGFMZ1l6amJRNHlGRHBQcnZSNGpicndYWDQ9Ci0tLS0tRU5EIENFUlRJRklDQVRFLS0tLS0K\nusers:\n- name: prod-admin\n  user:\n    client-certificate-data: LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUJPekNCNFFJVVU4VEFlbWRwdU13TlhoN2pNMzFpTkhhdy9ESXdDZ1lJS29aSXpqMEVBd0l3RWpFUU1BNEcKQTFVRUF3d0hjSEp2WkMxallUQWVGdzB5TmpFeE1qSXhOVEkzTkRCYUZ3MHpOakV4TVRreE5USTNOREJhTUM0eApFekFSQmdOVkJBTU1DblJsYzNRdFlXUnRhVzR4RnpBVkJnTlZCQW9NRG5ONWMzUmxiVHB0WVhOMFpYSnpNRmt3CkV3WUhLb1pJemowQ0FRWUlLb1pJemowREFRY0RRZ0FFUm9qUXhjOElIcnR2V1VMcGwwTnhIZmRndDRYQjJ2bngKcWdTTTRNME5ZSHg3ckhxcklKQ1lPWFRWOWM4N3pVUnMyMDI4NWczWkVTQ2RkeFlFWFFlM1VEQUtCZ2dxaGtqTwpQUVFEQWdOSkFEQkdBaUVBbDAyWS9ySm5mTXdIU0RVUXl6aGhNK2EwZUR5M2IvMjhLczRHaEgvdHlzRUNJUUMvCm9sT0ZTaGZGc3g1SjMrTWh5OFZrVVIyUFR4SFgwQ2FBRXQwZVFYcjdSZz09Ci0tLS0tRU5EIENFUlRJRklDQVRFLS0tLS0K\n    client-key-data: LS0tLS1CRUdJTiBQUklWQVRFIEtFWS0tLS0tCk1JR0hBZ0VBTUJNR0J5cUdTTTQ5QWdFR0NDcUdTTTQ5QXdFSEJHMHdhd0lCQVFRZ2dKQjg5dXpUckpxeHZGTEwKL0d1aForMDRZTXpiYlk2TkZ6RG5IZ0J6L0NtaFJBTkNBQVJHaU5ERnp3Z2V1MjlaUXVtWFEzRWQ5MkMzaGNIYQorZkdxQkl6Z3pRMWdmSHVzZXFzZ2tKZzVkTlgxenp2TlJHemJUYnptRGRrUklKMTNGZ1JkQjdkUQotLS0tLUVORCBQUklWQVRFIEtFWS0tLS0tCg==\ncontexts:\n- name: prod\n  context:\n    cluster: prod\n    user: prod-admin\n    namespace: default\ncurrent-context: prod\n"
}
`
	var set kube.ClusterSet
	err := json.Unmarshal([]byte(data), &set)
	require.NoError(t, err)
}
