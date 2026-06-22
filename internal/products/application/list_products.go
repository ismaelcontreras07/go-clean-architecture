package application

type ListProductsUseCase struct {
	repository ProductRepository
}

func NewListProductsUseCase(repository ProductRepository) *ListProductsUseCase {
	return &ListProductsUseCase{
		repository: repository,
	}
}

func (uc *ListProductsUseCase) Execute() ([]ProductOutput, error) {
	products, err := uc.repository.FindAll()
	if err != nil {
		return nil, err
	}

	output := make([]ProductOutput, 0, len(products))

	for _, product := range products {
		output = append(output, toProductOutput(product))
	}

	return output, nil
}
