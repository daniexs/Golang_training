package models

import "gorm.io/gorm"

type Customer struct {
	gorm.Model
	Name     string `gorm:"type:varchar(100);not null"`
	Email    string `gorm:"type:varchar(100);uniqueIndex"`
	Phone    string `gorm:"type:varchar(20)"`
	Password string `gorm:"type:varchar(100);not null"`
}
