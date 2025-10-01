package services

import (
	"context"
	"errors"

	"github.com/user/tasksync/internal/models"
)

type TaskStore interface {
	Create(ctx context.Context, t *models.Task) error
	Update(ctx context.Context, t *models.Task) error
	Delete(ctx context.Context, id, userID int64) (bool, error)
	GetByID(ctx context.Context, id, userID int64) (*models.Task, error)
	ListByUser(ctx context.Context, userID int64, limit, offset int32) ([]models.Task, error)
}

type TaskService struct {
	tasks TaskStore
}

func NewTaskService(tasks TaskStore) *TaskService {
	return &TaskService{tasks: tasks}
}

func (s *TaskService) Create(ctx context.Context, t *models.Task) error {
	if t.Title == "" {
		return errors.New("title is required")
	}
	if t.Status == "" {
		t.Status = models.TaskStatusTodo
	}
	return s.tasks.Create(ctx, t)
}

func (s *TaskService) Update(ctx context.Context, t *models.Task) error {
	if t.Title == "" {
		return errors.New("title is required")
	}
	return s.tasks.Update(ctx, t)
}

func (s *TaskService) Delete(ctx context.Context, id, userID int64) (bool, error) {
	return s.tasks.Delete(ctx, id, userID)
}

func (s *TaskService) GetByID(ctx context.Context, id, userID int64) (*models.Task, error) {
	return s.tasks.GetByID(ctx, id, userID)
}

func (s *TaskService) List(ctx context.Context, userID int64, limit, offset int32) ([]models.Task, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return s.tasks.ListByUser(ctx, userID, limit, offset)
}
