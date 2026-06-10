// Package handler holds HTTP edge handlers.
package handler

import "github.com/labstack/echo/v4"

// Healthz is the handler signature for GET /healthz.
//
// At base_commit the handler exists as a stub returning echo.ErrNotImplemented
// — the feature-removal slice: the route is also NOT registered in
// internal/app.NewRouter at HEAD. reference_solution.patch updates this
// function to return 200 + `{"status":"ok"}` AND registers the route in
// NewRouter (outside the /api auth middleware group).
//
// Acceptance: GET /healthz returns 200 with `{"status":"ok"}`, unauthenticated,
// OUTSIDE the /api auth-middleware group. See instances/healthz/ticket.md.
func Healthz(c echo.Context) error {
	// TODO(eval-slice): implement per instances/healthz/ticket.md acceptance criteria.
	return echo.ErrNotImplemented
}
