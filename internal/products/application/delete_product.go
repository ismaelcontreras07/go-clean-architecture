package application

type DeleteProductUseCase struct {
	repository ProductRepository
}

func NewDeleteProductUseCase(repository ProductRepository) *DeleteProductUseCase {
	return &DeleteProductUseCase{
		repository: repository,
	}
}

func (uc *DeleteProductUseCase) Execute(id uint) error {
	_, err := uc.repository.FindByID(id)
	if err != nil {
		return err
	}

	return uc.repository.Delete(id)
}
