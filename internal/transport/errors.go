// Package transport holds error-wrapping helpers at the layer boundary.
// GT convention: wrap layer-internal errors here so handlers return a clean
// echo.HTTPError or a typed transport error — never a raw service error.
//
// Phase 1 keeps this thin: one helper that maps any wrapped error to a 500
// JSON body. Reference solution and future plans may grow this; Phase 1 just
// establishes the layer.
package transport

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// ErrInternal returns a generic 500 with the given message. Used by handlers
// that catch service-layer errors and need to surface them at the HTTP edge
// without leaking internal details.
func ErrInternal(msg string) *echo.HTTPError {
	return echo.NewHTTPError(http.StatusInternalServerError, msg)
}
