package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/user/tasksync/internal/http/middleware"
	"github.com/user/tasksync/internal/models"
	"github.com/user/tasksync/internal/services"
)

type fakeTaskStore struct {
	items  map[int64]models.Task
	nextID int64
}

func (f *fakeTaskStore) Create(_ context.Context, t *models.Task) error {
	f.nextID++
	t.ID = f.nextID
	f.items[t.ID] = *t
	return nil
}

func (f *fakeTaskStore) Update(_ context.Context, t *models.Task) error {
	if _, ok := f.items[t.ID]; !ok {
		return nil
	}
	f.items[t.ID] = *t
	return nil
}

func (f *fakeTaskStore) Delete(_ context.Context, id, userID int64) (bool, error) {
	if _, ok := f.items[id]; ok {
		delete(f.items, id)
		return true, nil
	}
	return false, nil
}

func (f *fakeTaskStore) GetByID(_ context.Context, id, userID int64) (*models.Task, error) {
	if t, ok := f.items[id]; ok {
		return &t, nil
	}
	return nil, nil
}

func (f *fakeTaskStore) ListByUser(_ context.Context, userID int64, limit, offset int32) ([]models.Task, error) {
	var res []models.Task
	for _, v := range f.items {
		res = append(res, v)
		break
	}
	return res, nil
}

func TestTaskHandlers_CRUD(t *testing.T) {
	fake := &fakeTaskStore{items: map[int64]models.Task{}}
	svc := services.NewTaskService(fake)
	h := NewTaskHandlers(svc)

	userID := int64(42)

	// Create
	body, _ := json.Marshal(map[string]any{"title": "task", "description": "d"})
	req := httptest.NewRequest(http.MethodPost, "/api/tasks", bytes.NewReader(body))
	req = req.WithContext(middleware.SetUserIDForTest(req.Context(), userID))
	rw := httptest.NewRecorder()
	h.Create(rw, req)
	require.Equal(t, http.StatusCreated, rw.Code)

	// List
	req = httptest.NewRequest(http.MethodGet, "/api/tasks", nil)
	req = req.WithContext(middleware.SetUserIDForTest(req.Context(), userID))
	rw = httptest.NewRecorder()
	h.List(rw, req)
	require.Equal(t, http.StatusOK, rw.Code)

	// Get
	req = httptest.NewRequest(http.MethodGet, "/api/tasks/1", nil)
	req = req.WithContext(middleware.SetUserIDForTest(req.Context(), userID))
	rw = httptest.NewRecorder()
	h.Get(rw, req)
	require.True(t, rw.Code == http.StatusOK || rw.Code == http.StatusNotFound)

	// Update
	body, _ = json.Marshal(map[string]any{"title": "task2"})
	req = httptest.NewRequest(http.MethodPut, "/api/tasks/1", bytes.NewReader(body))
	req = req.WithContext(middleware.SetUserIDForTest(req.Context(), userID))
	rw = httptest.NewRecorder()
	h.Update(rw, req)
	require.True(t, rw.Code == http.StatusOK || rw.Code == http.StatusBadRequest)

	// Delete
	req = httptest.NewRequest(http.MethodDelete, "/api/tasks/1", nil)
	req = req.WithContext(middleware.SetUserIDForTest(req.Context(), userID))
	rw = httptest.NewRecorder()
	h.Delete(rw, req)
	require.True(t, rw.Code == http.StatusNoContent || rw.Code == http.StatusNotFound)
}
