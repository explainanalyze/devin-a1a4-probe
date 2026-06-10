package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// Version is an existing working route registered INSIDE the /api auth
// middleware group. It serves as the regression sentinel (P2P): any patch
// that breaks /api/version's behavior — including a careless one that strips
// the auth middleware globally — must be caught by TestExistingRoutesStillWork.
func Version(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{"version": "v1"})
}
