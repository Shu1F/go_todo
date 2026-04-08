package usecase

import (
	"github.com/Shu1F/go_todo/internal/api"
)

type todoRepository interface {
	FindAll() ([]api.Todo, error)
	FindByID(id int64) (api.Todo, error)
	Create(title string, completed bool) (api.Todo, error)
	Update(id int64, title *string, completed *bool) (api.Todo, error)
	Delete(id int64) error
}

type TodoUsecase struct {
	repo todoRepository
}

func NewTodoUsecase(repo todoRepository) *TodoUsecase {
	return &TodoUsecase{repo: repo}
}

func (u *TodoUsecase) ListTodos() ([]api.Todo, error) {
	return u.repo.FindAll()
}

func (u *TodoUsecase) CreateTodo(req api.CreateTodoJSONRequestBody) (api.Todo, error) {
	completed := false
	if req.Completed != nil {
		completed = *req.Completed
	}
	return u.repo.Create(req.Title, completed)
}

func (u *TodoUsecase) GetTodo(id int64) (api.Todo, error) {
	return u.repo.FindByID(id)
}

func (u *TodoUsecase) UpdateTodo(id int64, req api.UpdateTodoJSONRequestBody) (api.Todo, error) {
	return u.repo.Update(id, req.Title, req.Completed)
}

func (u *TodoUsecase) DeleteTodo(id int64) error {
	return u.repo.Delete(id)
}
