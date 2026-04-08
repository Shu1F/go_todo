package repository

import (
	"context"

	"github.com/Shu1F/go_todo/ent"
	"github.com/Shu1F/go_todo/internal/api"
)

type TodoRepository struct {
	client *ent.Client
}

func NewTodoRepository(client *ent.Client) *TodoRepository {
	return &TodoRepository{client: client}
}

func (r *TodoRepository) FindAll() ([]api.Todo, error) {
	todos, err := r.client.Todo.Query().All(context.Background())
	if err != nil {
		return nil, err
	}

	result := make([]api.Todo, len(todos))
	for i, t := range todos {
		result[i] = toAPITodo(t)
	}
	return result, nil
}

func (r *TodoRepository) FindByID(id int64) (api.Todo, error) {
	t, err := r.client.Todo.Get(context.Background(), id)
	if err != nil {
		return api.Todo{}, err
	}
	return toAPITodo(t), nil
}

func (r *TodoRepository) Create(title string, completed bool) (api.Todo, error) {
	t, err := r.client.Todo.
		Create().
		SetTitle(title).
		SetCompleted(completed).
		Save(context.Background())
	if err != nil {
		return api.Todo{}, err
	}
	return toAPITodo(t), nil
}

func (r *TodoRepository) Update(id int64, title *string, completed *bool) (api.Todo, error) {
	builder := r.client.Todo.UpdateOneID(id)
	if title != nil {
		builder.SetTitle(*title)
	}
	if completed != nil {
		builder.SetCompleted(*completed)
	}

	t, err := builder.Save(context.Background())
	if err != nil {
		return api.Todo{}, err
	}
	return toAPITodo(t), nil
}

func (r *TodoRepository) Delete(id int64) error {
	return r.client.Todo.DeleteOneID(id).Exec(context.Background())
}

// ent.Todo → api.Todo の変換
func toAPITodo(t *ent.Todo) api.Todo {
	return api.Todo{
		Id:        t.ID,
		Title:     t.Title,
		Completed: t.Completed,
		CreatedAt: t.CreatedAt,
		UpdatedAt: t.UpdatedAt,
	}
}
