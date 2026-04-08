package handler

import (
	"net/http"

	"github.com/labstack/echo/v4"

	"github.com/Shu1F/go_todo/internal/api"
)

type todoUsecase interface {
	ListTodos() ([]api.Todo, error)
	CreateTodo(req api.CreateTodoJSONRequestBody) (api.Todo, error)
	GetTodo(id int64) (api.Todo, error)
	UpdateTodo(id int64, req api.UpdateTodoJSONRequestBody) (api.Todo, error)
	DeleteTodo(id int64) error
}

// TodoHandler は api.ServerInterface を実装する。
// HTTP リクエストの受け取り → usecase 呼び出し → レスポンス返却 だけを担当する。
type TodoHandler struct {
	usecase todoUsecase
}

func NewTodoHandler(usecase todoUsecase) *TodoHandler {
	return &TodoHandler{usecase: usecase}
}

// --- ここから api.ServerInterface の実装 ---

func (h *TodoHandler) ListTodos(ctx echo.Context) error {
	todos, err := h.usecase.ListTodos()
	if err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, todos)
}

func (h *TodoHandler) CreateTodo(ctx echo.Context) error {
	var req api.CreateTodoJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	todo, err := h.usecase.CreateTodo(req)
	if err != nil {
		return err
	}
	return ctx.JSON(http.StatusCreated, todo)
}

func (h *TodoHandler) GetTodo(ctx echo.Context, id int64) error {
	todo, err := h.usecase.GetTodo(id)
	if err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, todo)
}

func (h *TodoHandler) UpdateTodo(ctx echo.Context, id int64) error {
	var req api.UpdateTodoJSONRequestBody
	if err := ctx.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, err.Error())
	}

	todo, err := h.usecase.UpdateTodo(id, req)
	if err != nil {
		return err
	}
	return ctx.JSON(http.StatusOK, todo)
}

func (h *TodoHandler) DeleteTodo(ctx echo.Context, id int64) error {
	if err := h.usecase.DeleteTodo(id); err != nil {
		return err
	}
	return ctx.NoContent(http.StatusNoContent)
}
