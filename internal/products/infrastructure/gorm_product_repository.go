package infrastructure

import (
	"errors"

	"clean-architecture/internal/products/application"
	"clean-architecture/internal/products/domain"

	"gorm.io/gorm"
)

type GormProductRepository struct {
	db *gorm.DB
}

func NewGormProductRepository(db *gorm.DB) *GormProductRepository {
	return &GormProductRepository{
		db: db,
	}
}

func (r *GormProductRepository) Create(product *domain.Product) error {
	return r.db.Create(product).Error
}

func (r *GormProductRepository) FindAll() ([]domain.Product, error) {
	var products []domain.Product

	err := r.db.Order("id desc").Find(&products).Error
	if err != nil {
		return nil, err
	}

	return products, nil
}

func (r *GormProductRepository) FindByID(id uint) (*domain.Product, error) {
	var product domain.Product

	err := r.db.First(&product, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, application.ErrProductNotFound
		}

		return nil, err
	}

	return &product, nil
}

func (r *GormProductRepository) Update(product *domain.Product) error {
	return r.db.Save(product).Error
}

func (r *GormProductRepository) Delete(id uint) error {
	result := r.db.Delete(&domain.Product{}, id)

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return application.ErrProductNotFound
	}

	return nil
}
