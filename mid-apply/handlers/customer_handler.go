package handlers

import (
	"mid-apply/dto"
	"mid-apply/models"
	"mid-apply/services"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type CustomerHandler struct {
	service services.CustomerService
}

func NewCustomerHandler(service services.CustomerService) *CustomerHandler {
	return &CustomerHandler{
		service: service,
	}
}

func (h *CustomerHandler) CreateCustomer(c echo.Context) error {
	var req dto.CreateCustomerRequest

	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "Invalid request body",
		})
	}

	customer := models.Customer{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}

	if err := h.service.CreateCustomer(&customer); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": err.Error(),
		})
	}

	response := dto.CustomerResponse{
		ID:    customer.ID,
		Name:  customer.Name,
		Email: customer.Email,
	}

	return c.JSON(http.StatusCreated, response)
}

func (h *CustomerHandler) GetCustomerByID(c echo.Context) error {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "Invalid customer ID",
		})
	}

	customer, err := h.service.GetCustomerByID(uint(id))
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"message": "Customer not found",
		})
	}

	response := dto.CustomerResponse{
		ID:    customer.ID,
		Name:  customer.Name,
		Email: customer.Email,
	}

	return c.JSON(http.StatusOK, response)
}

func (h *CustomerHandler) GetAllCustomers(c echo.Context) error {
	customers, err := h.service.GetAllCustomers()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Failed to get customers",
		})
	}

	responses := make([]dto.CustomerResponse, 0, len(customers))

	for _, customer := range customers {
		responses = append(responses, dto.CustomerResponse{
			ID:    customer.ID,
			Name:  customer.Name,
			Email: customer.Email,
		})
	}

	return c.JSON(http.StatusOK, responses)
}
