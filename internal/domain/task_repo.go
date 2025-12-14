package domain

type TaskRepo interface {
	GetByID(id int) (*Task, error)
	GetAll() ([]*Task, error)
	Add(task *Task) error
	Update(task *Task) error
	Delete(id int) error
}
