package config

import (
	"mid-apply/models"

	"gorm.io/gorm"
)

func RunMigration(db *gorm.DB) error {
	return db.AutoMigrate(&models.Customer{})
}
