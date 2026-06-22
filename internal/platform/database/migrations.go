package database

import (
	"clean-architecture/internal/products/domain"

	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	return db.AutoMigrate(
		&domain.Product{},
	)
}
