package application

import (
	"cliTask/internal/domain"
	"time"
)

// Работает с domain
type AddTaskUseCase struct {
	Repo domain.TaskRepo
	Now  func() time.Time
}

// Execute добавляет задачу с описанием description.
func (uc *AddTaskUseCase) Execute(description string) (*domain.Task, error) {
	if uc.Now == nil {
		uc.Now = time.Now
	}
	now := uc.Now

	// Получить все задачи из репозитория
	tasks, err := uc.Repo.GetAll()
	if err != nil {
		return nil, err
	}

	// Получить все задачи, вычислить новый ID (максимальный + 1).
	var MaxID int
	for _, t := range tasks {
		if t.ID > MaxID {
			MaxID = t.ID
		}
	}
	// Новый ID
	newID := MaxID + 1

	// Создать задачу через конструктор
	task, err := domain.NewTask(newID, description, now())
	if err != nil {
		return nil, err
	}

	if err := uc.Repo.Add(task); err != nil {
		return nil, err
	}

	return task, nil

}
