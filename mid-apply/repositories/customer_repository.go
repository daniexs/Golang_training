package repositories

import (
	"mid-apply/models"

	"gorm.io/gorm"
)

// Contract
type CustomerRepository interface {
	Create(customer *models.Customer) error
	FindByID(id uint) (*models.Customer, error)
	FindAll() ([]models.Customer, error)
}

// Implementation
type customerRepository struct {
	db *gorm.DB
}

func NewCustomerRepository(db *gorm.DB) CustomerRepository {
	return &customerRepository{db: db}
}

func (r *customerRepository) Create(customer *models.Customer) error {
	return r.db.Create(customer).Error
}

func (r *customerRepository) FindByID(id uint) (*models.Customer, error) {
	var customer models.Customer

	err := r.db.First(&customer, id).Error
	if err != nil {
		return nil, err
	}

	return &customer, nil
}

func (r *customerRepository) FindAll() ([]models.Customer, error) {
	var customers []models.Customer

	err := r.db.Find(&customers).Error
	if err != nil {
		return nil, err
	}

	return customers, nil
}
