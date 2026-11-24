package todo

import (
	"context"

	"github.com/google/uuid"
	"github.com/hoangichtran1-sys/go-todo-app/internal/repository"
)

type svc struct {
	repo *repository.Queries
}

func NewService(repo *repository.Queries) *svc {
	return &svc{
		repo: repo,
	}
}

func (s *svc) CreateTodo(ctx context.Context, data repository.InsertTodoParams) (repository.Todo, error) {
	return s.repo.InsertTodo(ctx, data)
}

func (s *svc) UpdateTodo(ctx context.Context, data repository.UpdateTodoParams) error {
	return s.repo.UpdateTodo(ctx, data)
}

func (s *svc) DeleteTodo(ctx context.Context, id uuid.UUID, userId uuid.UUID) error {
	deleteParams := repository.DeleteTodoParams{
		ID: id,
		UserID: userId,
	}
	return s.repo.DeleteTodo(ctx, deleteParams)
}

func (s *svc) FindAllTodos(ctx context.Context, userId uuid.UUID) ([]repository.Todo, error) {
	todos, err := s.repo.FindAllTodos(ctx, userId)
	if err != nil {
		return nil, err
	}

	if todos == nil {
		return []repository.Todo{}, nil
	}

	return todos, nil
}

func (s *svc) FindTodoByID(ctx context.Context, userId uuid.UUID, id uuid.UUID) (repository.Todo, error) {
	params := repository.FindTodoByIDParams{
		UserID: userId,
		ID: id,
	}
	return s.repo.FindTodoByID(ctx, params)
}