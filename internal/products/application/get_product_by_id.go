package application

type GetProductByIDUseCase struct {
	repository ProductRepository
}

func NewGetProductByIDUseCase(repository ProductRepository) *GetProductByIDUseCase {
	return &GetProductByIDUseCase{
		repository: repository,
	}
}

func (uc *GetProductByIDUseCase) Execute(id uint) (*ProductOutput, error) {
	product, err := uc.repository.FindByID(id)
	if err != nil {
		return nil, err
	}

	output := toProductOutput(*product)

	return &output, nil
}
