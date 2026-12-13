package routes

import (
	"mid-apply/handlers"

	"github.com/labstack/echo/v4"
)

func CustomerRoutes(e *echo.Echo, h *handlers.CustomerHandler) {
	e.POST("/customers", h.CreateCustomer)
	e.GET("/customers", h.GetAllCustomers)
	e.GET("/customers/:id", h.GetCustomerByID)
}
