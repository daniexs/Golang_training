package services

import (
	"errors"
	"strings"

	"mid-apply/models"
	"mid-apply/repositories"
)

type CustomerService interface {
	CreateCustomer(customer *models.Customer) error
	GetCustomerByID(id uint) (*models.Customer, error)
	GetAllCustomers() ([]models.Customer, error)
}

type customerService struct {
	repo repositories.CustomerRepository
}

func NewCustomerService(repo repositories.CustomerRepository) CustomerService {
	return &customerService{
		repo: repo,
	}
}

func (s *customerService) CreateCustomer(customer *models.Customer) error {
	if strings.TrimSpace(customer.Name) == "" {
		return errors.New("customer name is required")
	}

	if strings.TrimSpace(customer.Email) == "" {
		return errors.New("customer email is required")
	}

	return s.repo.Create(customer)
}

func (s *customerService) GetCustomerByID(id uint) (*models.Customer, error) {
	if id == 0 {
		return nil, errors.New("invalid customer ID")
	}

	return s.repo.FindByID(id)
}

func (s *customerService) GetAllCustomers() ([]models.Customer, error) {
	return s.repo.FindAll()
}
