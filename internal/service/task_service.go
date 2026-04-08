package service

import (
	"context"
	"errors"
	"strings"

	"practice/taskflow/internal/domain"
	"practice/taskflow/internal/repository"
)

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{repo: repo}
}

func (s *TaskService) List(ctx context.Context) ([]domain.Task, error) {
	return s.repo.List(ctx)
}

func (s *TaskService) Create(ctx context.Context, t *domain.Task) error {
	if err := validateTask(t); err != nil {
		return err
	}
	return s.repo.Create(ctx, t)
}

func (s *TaskService) Update(ctx context.Context, t *domain.Task) error {
	if t.ID <= 0 {
		return errors.New("id must be greater than zero")
	}
	if err := validateTask(t); err != nil {
		return err
	}
	return s.repo.Update(ctx, t)
}

func (s *TaskService) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return errors.New("id must be greater than zero")
	}
	return s.repo.Delete(ctx, id)
}

func validateTask(t *domain.Task) error {
	t.Title = strings.TrimSpace(t.Title)
	t.Description = strings.TrimSpace(t.Description)

	if t.Title == "" {
		return errors.New("title is required")
	}
	if len(t.Title) > 120 {
		return errors.New("title too long, max 120 characters")
	}
	if len(t.Description) > 2000 {
		return errors.New("description too long, max 2000 characters")
	}
	switch t.Status {
	case domain.StatusTodo, domain.StatusInProgress, domain.StatusDone:
	default:
		return errors.New("status must be one of: todo, in_progress, done")
	}
	return nil
}
