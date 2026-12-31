package error

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	oapimw "github.com/oapi-codegen/nethttp-middleware"
	"github.com/santhosh-tekuri/jsonschema/v6"
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

var printer = message.NewPrinter(language.English)

func OAPIRequestErrorHandler(logger *slog.Logger) func(w http.ResponseWriter, r *http.Request, err error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		e, ok := errors.AsType[*APIError](err)
		if !ok {
			logger.Error("internal error occurred", "err", err)
			internal := APIError{
				Type:       "internal",
				Message:    "internal error occurred",
				StatusCode: http.StatusInternalServerError,
			}
			w.WriteHeader(internal.StatusCode)
			_ = json.NewEncoder(w).Encode(internal)
			return
		}

		w.WriteHeader(e.StatusCode)
		_ = json.NewEncoder(w).Encode(e)
	}
}

func OAPIValidationErrorHandler() oapimw.ErrorHandlerWithOpts {
	return func(ctx context.Context, err error, w http.ResponseWriter, r *http.Request, opts oapimw.ErrorHandlerOpts) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		apiErr := ValidationFailed("invalid request", fieldErrors(err, "")...)
		_ = json.NewEncoder(w).Encode(apiErr)
	}
}

func fieldErrors(err error, name string) []Field {
	switch e := err.(type) {
	case openapi3.MultiError:
		var out []Field
		for _, sub := range e {
			out = append(out, fieldErrors(sub, name)...)
		}
		return out

	// every schema error sits inside a request error.
	// unwrap to get the schema error.
	case *openapi3filter.RequestError:
		if e.Parameter != nil {
			name = e.Parameter.Name
		}
		if e.Err == nil {
			return []Field{
				{
					Name:   name,
					Reason: e.Reason,
				},
			}
		}
		return fieldErrors(e.Err, name)
	case *openapi3.SchemaError:
		reason := e.Reason
		if ve, ok := errors.AsType[*jsonschema.ValidationError](e); ok {
			// only a wrapper, so look at the actual errors inside it
			if causes, ok := errors.AsType[openapi3.MultiError](e.Origin); ok {
				return fieldErrors(causes, name)
			}
			reason = ve.ErrorKind.LocalizedString(printer)
		}

		path := e.JSONPointer()
		if name != "" {
			path = append([]string{name}, path...)
		}
		return []Field{
			{
				Name:   strings.Join(path, "."),
				Reason: reason,
			},
		}
	default: // e.g. malformed JSON
		return []Field{
			{
				Name:   name,
				Reason: err.Error(),
			},
		}
	}
}
