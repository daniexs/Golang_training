package main

import (
	"log"
	"mid-apply/handlers"
	customMiddleware "mid-apply/middleware"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment system")
	}
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok, no secure")
	})
	e.POST("/login", handlers.Login)
	e.GET("/secure", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Access granted",
		})
	}, customMiddleware.APIKeyMiddleware)
	e.Logger.Fatal(e.Start("localhost:8080"))
}
