package handlers

import (
	customMiddleware "mid-apply/middleware"
	"net/http"

	"github.com/labstack/echo/v4"
)

func Login(c echo.Context) error {
	usernameData := "admin"
	passwordData := "123456"
	var idData int64 = 1
	role := "admin"
	// TODO 1: Buat struct request
	type DataRequest struct {
		Username string `json:"username" validate:"required"`
		Password string `json:"password" validate:"required"`
	}

	// TODO 2: Bind JSON request
	req := new(DataRequest)
	if err := c.Bind(req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "Invalid request body",
		})
	}
	// TODO 3: Validasi username dan password
	if req.Username != usernameData {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "Username not registered",
		})
	}
	if req.Password != passwordData {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "Username or Password incorect",
		})
	}
	access_token, err := customMiddleware.GenerateToken(req.Username, idData, role)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "JWT sigh token error",
		})
	}
	return c.JSON(http.StatusOK, map[string]string{
		"access_token": access_token,
	})
}
