package domain

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

// Структура задачи
type Task struct {
	ID          int
	Description string
	Status      TaskStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// методы
func (t *Task) MarkInProgress() error {
	if t.Status == StatusDone {
		return fmt.Errorf("cannot move done task to in-progress")
	}
	if t.Status == StatusInProgress {
		return nil
	}
	t.Status = StatusInProgress
	return nil
}

func (t *Task) MarkDone() error {
	if t.Status == StatusDone {
		return nil
	}
	t.Status = StatusDone
	return nil
}
func (t *Task) UpdateDescription(newDescription string) error {
	if strings.TrimSpace(newDescription) == "" {
		return errors.New("description cannot be empty")
	}
	t.Description = newDescription
	return nil
}
func NewTask(id int, description string, now time.Time) (*Task, error) {
	if strings.TrimSpace(description) == "" {
		return nil, errors.New("description cannot be empty")
	}
	return &Task{
		ID:          id,
		Description: description,
		Status:      StatusToDo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil

}
