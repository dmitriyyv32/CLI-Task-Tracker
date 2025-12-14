package application

import (
	"cliTask/internal/domain"
	"time"
)

type MarkTaskProgressUseCase struct {
	Repo domain.TaskRepo
	Now  func() time.Time
}

func (uc *MarkTaskProgressUseCase) Execute(id int) (*domain.Task, error) {
	if uc.Now == nil {
		uc.Now = time.Now
	}

	task, err := uc.Repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	if err := task.MarkInProgress(); err != nil {
		return nil, err
	}

	task.UpdatedAt = uc.Now()

	if err := uc.Repo.Update(task); err != nil {
		return nil, err
	}

	return task, nil
}
