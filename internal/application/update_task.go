package application

import (
	"cliTask/internal/domain"
	"time"
)

// UpdateTaskUseCase работает с domain
type UpdateTaskUseCase struct {
	Repo domain.TaskRepo
	Now  func() time.Time
}

// Execute обновляет описание задачи по ID.
func (uc *UpdateTaskUseCase) Execute(id int, newDescription string) (*domain.Task, error) {
	if uc.Now == nil {
		uc.Now = time.Now
	}

	// Получить задачу по ID
	task, err := uc.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	// Обновить описание задачи
	if err := task.UpdateDescription(newDescription); err != nil {
		return nil, err
	}

	// Обновить время обновления
	task.UpdatedAt = uc.Now()

	// Сохранить обновленную задачу в репозитории
	if err := uc.Repo.Update(task); err != nil {
		return nil, err
	}
	return task, nil

}
