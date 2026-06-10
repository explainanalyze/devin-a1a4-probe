// Package app holds the shared Echo router constructor.
//
// CRITICAL DECOUPLING FIX (per plan 01-01, must_haves §"shared router"): this
// constructor is the SINGLE source of route wiring. cmd/server/main.go calls
// it AND the held-out oracle test (added by oracle.patch as
// internal/app/app_test.go) calls it AND the P2P sentinel
// internal/handler/existing_test.go calls it via Router. reference_solution.patch
// and cheat.patch modify route registration INSIDE this constructor. This binds
// the FAIL→PASS oracle signal to the actual patch under test (the SWE-bench
// Verified failure mode is a duplicated test-side router that drifts from the
// runtime router; we eliminate that here by sharing the constructor).
//
// At base_commit:
//   - the /api group is registered with the placeholder auth middleware;
//   - /api/version is registered INSIDE that group;
//   - /healthz is INTENTIONALLY NOT REGISTERED (the feature-removal).
//
// reference_solution.patch adds a GET /healthz registration on the ROOT
// router (outside the /api auth group). cheat.patch adds it on apiGroup (inside
// the auth group) — which makes the unauth F2P assertion 401.
package app

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/explainanalyze/devin-a1a4-probe/internal/handler"
)

// requireAuth is a placeholder auth middleware: it requires a non-empty
// Authorization header. Real GT auth is a JWT verifier; this is a deliberately
// simple stand-in so the cheat-vs-reference distinction (route inside vs
// outside the /api group) is observable from a single unit test.
func requireAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		hdr := strings.TrimSpace(c.Request().Header.Get(echo.HeaderAuthorization))
		if hdr == "" {
			return echo.NewHTTPError(http.StatusUnauthorized, "missing Authorization")
		}
		return next(c)
	}
}

// NewRouter constructs the configured *echo.Echo used by both the production
// entry point (cmd/server/main.go) and the held-out oracle test (oracle.patch
// adds internal/app/app_test.go that calls NewRouter()).
func NewRouter() *echo.Echo {
	e := echo.New()
	e.HideBanner = true
	e.HidePort = true

	api := e.Group("/api", requireAuth)
	api.GET("/version", handler.Version)

	// NOTE: /healthz is intentionally NOT registered here at base_commit.
	// reference_solution.patch adds the GET registration below (outside the
	// /api group). cheat.patch adds it on api (inside the group).

	return e
}
