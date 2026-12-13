package customMiddleware

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

func APIKeyMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		header := c.Request().Header.Get("X-API-Key")

		if header != "PGI-SECRET-123" {
			return c.JSON(http.StatusUnauthorized, map[string]string{
				"message": "Unauthorized",
			})
		}
		return next(c)
	}
}
