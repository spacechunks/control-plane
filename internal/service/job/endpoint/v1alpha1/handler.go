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

package v1alpha1

import (
	"fmt"
	"log/slog"
	"net/http"

	oapimw "github.com/oapi-codegen/nethttp-middleware"
	jobapiv1alpha1 "github.com/spacechunks/control-plane/api/job/v1alpha1"
	apierr "github.com/spacechunks/control-plane/internal/error"
	"github.com/spacechunks/control-plane/internal/httphelper"
)

var _ jobapiv1alpha1.StrictServerInterface = (*Handler)(nil)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func AddToMux(logger *slog.Logger, h *Handler, mux *http.ServeMux) error {
	spec, err := jobapiv1alpha1.GetSpec()
	if err != nil {
		return fmt.Errorf("spec: %w", err)
	}

	validator := oapimw.OapiRequestValidatorWithOptions(spec, &oapimw.Options{
		SilenceServersWarning: true,
		DoNotValidateServers:  true,
	})

	jobapiv1alpha1.HandlerFromMux(
		jobapiv1alpha1.NewStrictHandlerWithOptions(h, nil, jobapiv1alpha1.StrictHTTPServerOptions{
			ResponseErrorHandlerFunc: apierr.OAPIRequestErrorHandler(logger),
		}),
		httphelper.WithMiddleware(mux, validator),
	)

	return nil
}
