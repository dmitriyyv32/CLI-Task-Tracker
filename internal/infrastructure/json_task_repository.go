package infrastructure

import (
	"cliTask/internal/domain"
	"encoding/json"
	"errors"
	"fmt"
	"os"
)

type JSONTaskRepo struct {
	FilePath string
}

// Загрузка файла с задачами
func (r *JSONTaskRepo) load() ([]*domain.Task, error) {
	data, err := os.ReadFile(r.FilePath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// файла нет - значит задач тоже нет
			return []*domain.Task{}, nil
		}
		return nil, fmt.Errorf("read file %w:", err)
	}

	if len(data) == 0 {
		return []*domain.Task{}, nil
	}

	// Парсим файл и передаем его в структуру tasks
	var tasks []*domain.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, fmt.Errorf("unmarshal tasks %w:", err)
	}

	return tasks, nil
}

// Сохраняем файл с задачами
func (r *JSONTaskRepo) save(tasks []*domain.Task) error {
	data, err := json.MarshalIndent(tasks, "", " ")
	if err != nil {
		return fmt.Errorf("marshal tasks %w:", err)
	}

	if err := os.WriteFile(r.FilePath, data, 0644); err != nil {
		return fmt.Errorf("write file %w", err)
	}
	return nil
}

func (r *JSONTaskRepo) GetAll() ([]*domain.Task, error) {
	return r.load()
}

func (r *JSONTaskRepo) GetByID(id int) (*domain.Task, error) {
	tasks, err := r.load()
	if err != nil {
		return nil, err
	}

	for _, t := range tasks {
		if t.ID == id {
			return t, nil
		}
	}

	return nil, errors.New("task no found")

}

func (r *JSONTaskRepo) Add(task *domain.Task) error {
	tasks, err := r.load()
	if err != nil {
		return err
	}

	tasks = append(tasks, task)
	return r.save(tasks)
}

func (r *JSONTaskRepo) Update(task *domain.Task) error {
	tasks, err := r.load()
	if err != nil {
		return err
	}

	updated := false
	for i, t := range tasks {
		if t.ID == task.ID {
			tasks[i] = task
			updated = true

		}
	}

	if !updated {
		return errors.New("task no found")
	}

	return r.save(tasks)
}

func (r *JSONTaskRepo) Delete(id int) error {
	tasks, err := r.load()
	if err != nil {
		return err
	}

	idx := -1
	for i, t := range tasks {
		if t.ID == id {
			idx = i
			break
		}
	}
	if idx == -1 {
		return errors.New("task not found")
	}

	tasks = append(tasks[:idx], tasks[idx+1:]...)
	return r.save(tasks)
}
