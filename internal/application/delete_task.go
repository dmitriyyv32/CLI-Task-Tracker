package application

import "cliTask/internal/domain"

// DeleteTaskUseCase работает с domain
type DeleteTaskUseCase struct {
	Repo domain.TaskRepo
}

// Execute удаляет задачу по ID.
func (uc *DeleteTaskUseCase) Execute(id int) error {
	// Можно проверить наличие
	_, err := uc.Repo.GetByID(id)
	if err != nil {
		return err
	}

	return uc.Repo.Delete(id)
}
