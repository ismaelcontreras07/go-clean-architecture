package application

import (
	"strings"

	"clean-architecture/internal/products/domain"
)

type CreateProductUseCase struct {
	repository ProductRepository
}

func NewCreateProductUseCase(repository ProductRepository) *CreateProductUseCase {
	return &CreateProductUseCase{
		repository: repository,
	}
}

type CreateProductInput struct {
	Name        string
	Description string
	Price       float64
	Stock       int
}

func (uc *CreateProductUseCase) Execute(input CreateProductInput) (*ProductOutput, error) {
	name := strings.TrimSpace(input.Name)

	if name == "" {
		return nil, ErrProductNameRequired
	}

	if input.Price < 0 {
		return nil, ErrProductPriceInvalid
	}

	if input.Stock < 0 {
		return nil, ErrProductStockInvalid
	}

	product := domain.Product{
		Name:        name,
		Description: input.Description,
		Price:       input.Price,
		Stock:       input.Stock,
	}

	if err := uc.repository.Create(&product); err != nil {
		return nil, err
	}

	output := toProductOutput(product)

	return &output, nil
}
