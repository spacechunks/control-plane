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

package error

import (
	"fmt"
	"net/http"
)

type APIError struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
}

type ValidationError struct {
	APIError
	Fields []Field `json:"fields"`
}

type Field struct {
	Name   string `json:"name"`
	Reason string `json:"reason"`
}

func ValidationFailed(msg string, fields ...Field) *ValidationError {
	return &ValidationError{
		Type:       "bad_request",
		Message:    msg,
		StatusCode: http.StatusBadRequest,
		Fields:     fields,
	}
}

func BadRequest(msg string) *APIError {
	return &APIError{
		Type:       "bad_request",
		Message:    msg,
		StatusCode: http.StatusBadRequest,
	}
}

func NotFound(msg string) *APIError {
	return &APIError{
		Type:       "not_found",
		Message:    msg,
		StatusCode: http.StatusNotFound,
	}
}

func Unimplemented(msg string) *APIError {
	return &APIError{
		Type:       "unimplemented",
		Message:    msg,
		StatusCode: http.StatusNotImplemented,
	}
}

func Conflict(msg string) *APIError {
	return &APIError{
		Type:       "conflict",
		Message:    msg,
		StatusCode: http.StatusConflict,
	}
}

func ResourceExhausted(msg string) *APIError {
	return &APIError{
		Type:       "resource_exhausted",
		Message:    msg,
		StatusCode: http.StatusConflict,
	}
}

func (e APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}
