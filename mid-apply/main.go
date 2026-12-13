package main

import (
	"log"
	"mid-apply/config"
	"mid-apply/handlers"
	customMiddleware "mid-apply/middleware"
	"mid-apply/repositories"
	"mid-apply/routes"
	"mid-apply/services"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("File .env tidak ditemukan, menggunakan environment system")
	}
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatal("Database conection failed", err)
	}
	if err := config.RunMigration(db); err != nil {
		log.Fatal("Migration failed", err)
	}

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	customerRepo := repositories.NewCustomerRepository(db)
	customerService := services.NewCustomerService(customerRepo)
	customerHandler := handlers.NewCustomerHandler(customerService)

	e.GET("/", func(c echo.Context) error {
		return c.String(http.StatusOK, "ok, no secure")
	})
	e.POST("/login", handlers.Login)
	e.GET("/secure", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Access granted",
		})
	}, customMiddleware.APIKeyMiddleware)
	routes.CustomerRoutes(e, customerHandler)
	e.Logger.Fatal(e.Start("localhost:8080"))
}
