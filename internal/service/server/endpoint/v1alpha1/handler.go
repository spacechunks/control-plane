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
	"strings"

	oapimw "github.com/oapi-codegen/nethttp-middleware"
	serverapiv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	apierr "github.com/spacechunks/control-plane/internal/error"
	"github.com/spacechunks/control-plane/internal/httphelper"
	"github.com/spacechunks/control-plane/internal/service/server/flavor"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

var _ serverapiv1alpha1.StrictServerInterface = (*Handler)(nil)

type Handler struct {
	serverService server.Service
	imageService  image.Service
	flavorService flavor.Service
}

func NewHandler(serverService server.Service, imageService image.Service, flavorService flavor.Service) *Handler {
	return &Handler{
		serverService: serverService,
		imageService:  imageService,
		flavorService: flavorService,
	}
}

func AddToMux(logger *slog.Logger, h *Handler, mux *http.ServeMux) error {
	spec, err := serverapiv1alpha1.GetSpec()
	if err != nil {
		return fmt.Errorf("spec: %w", err)
	}

	validator := oapimw.OapiRequestValidatorWithOptions(spec, &oapimw.Options{
		ErrorHandlerWithOpts:  apierr.OAPIValidationErrorHandler(),
		SilenceServersWarning: true,
		DoNotValidateServers:  true,
		Skipper: func(r *http.Request) bool {
			// the upload body is up to 1 GB, validating it would buffer it all in memory
			// the handler checks the form field and the archive itself
			return r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/upload")
		},
	})

	serverapiv1alpha1.HandlerFromMux(
		serverapiv1alpha1.NewStrictHandlerWithOptions(h, nil, serverapiv1alpha1.StrictHTTPServerOptions{
			ResponseErrorHandlerFunc: apierr.OAPIRequestErrorHandler(logger),
		}),
		httphelper.WithMiddleware(mux, validator),
	)

	return nil
}
