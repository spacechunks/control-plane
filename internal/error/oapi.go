package error

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
)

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
