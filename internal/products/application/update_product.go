package application

import "strings"

type UpdateProductUseCase struct {
	repository ProductRepository
}

func NewUpdateProductUseCase(repository ProductRepository) *UpdateProductUseCase {
	return &UpdateProductUseCase{
		repository: repository,
	}
}

type UpdateProductInput struct {
	ID          uint
	Name        string
	Description string
	Price       float64
	Stock       int
}

func (uc *UpdateProductUseCase) Execute(input UpdateProductInput) (*ProductOutput, error) {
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

	product, err := uc.repository.FindByID(input.ID)
	if err != nil {
		return nil, err
	}

	product.Name = name
	product.Description = input.Description
	product.Price = input.Price
	product.Stock = input.Stock

	if err := uc.repository.Update(product); err != nil {
		return nil, err
	}

	output := toProductOutput(*product)

	return &output, nil
}
