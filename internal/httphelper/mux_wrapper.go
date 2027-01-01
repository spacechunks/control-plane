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

package httphelper

import "net/http"

// WrapMux satisfies the generated api.ServeMux interface. every route a service
// registers through it lands on the shared mux, wrapped in that service's middleware.
type WrapMux struct {
	mux *http.ServeMux
	mw  func(http.Handler) http.Handler
}

func (m WrapMux) HandleFunc(pattern string, h func(http.ResponseWriter, *http.Request)) {
	m.mux.Handle(pattern, m.mw(http.HandlerFunc(h)))
}

func (m WrapMux) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	m.mux.ServeHTTP(w, r)
}

func WithMiddleware(mux *http.ServeMux, mw func(http.Handler) http.Handler) WrapMux {
	return WrapMux{mux: mux, mw: mw}
}
