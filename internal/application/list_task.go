package application

import "cliTask/internal/domain"

// Задача use case — получить список задач из TaskRepository
// и опционально отфильтровать по статусу (todo, in-progress, done).
// Он ничего не знает про os.Args и формат вывода — только про домен.

type ListTasksUseCase struct {
	Repo domain.TaskRepo
}

// status == nil  → вернуть все задачи
// status != nil → вернуть только с этим статусом
func (uc *ListTasksUseCase) Execute(status *domain.TaskStatus) ([]*domain.Task, error) {
	tasks, err := uc.Repo.GetAll()
	if err != nil {
		return nil, err
	}

	if status == nil {
		return tasks, nil
	}

	filtered := make([]*domain.Task, 0, len(tasks))
	for _, t := range tasks {
		if t.Status == *status {
			filtered = append(filtered, t)
		}
	}

	return filtered, nil
}
