package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/require"

	"github.com/user/tasksync/internal/models"
	"github.com/user/tasksync/internal/services"
)

type fakeUserRepo struct {
	users  map[string]*models.User
	nextID int64
}

func (f *fakeUserRepo) Create(ctx context.Context, u *models.User) error {
	if _, ok := f.users[u.Email]; ok {
		return nil
	}
	f.nextID++
	u.ID = f.nextID
	f.users[u.Email] = &models.User{ID: u.ID, Email: u.Email, Password: u.Password}
	return nil
}
func (f *fakeUserRepo) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return f.users[email], nil
}
func (f *fakeUserRepo) GetByID(ctx context.Context, id int64) (*models.User, error) { return nil, nil }

func TestAuthHandlers_RegisterAndLogin(t *testing.T) {
	repo := &fakeUserRepo{users: map[string]*models.User{}}
	authSvc := services.NewAuthService((*servicesToRepoAdapter)(repo), "testsecret")
	h := NewAuthHandlers(authSvc)

	// register
	regBody, _ := json.Marshal(map[string]string{"email": "a@example.com", "password": "pass"})
	req := httptest.NewRequest(http.MethodPost, "/api/register", bytes.NewReader(regBody))
	rw := httptest.NewRecorder()
	h.Register(rw, req)
	reqRes := rw.Result()
	require.Equal(t, http.StatusCreated, reqRes.StatusCode)

	// login
	loginBody, _ := json.Marshal(map[string]string{"email": "a@example.com", "password": "pass"})
	req = httptest.NewRequest(http.MethodPost, "/api/login", bytes.NewReader(loginBody))
	rw = httptest.NewRecorder()
	h.Login(rw, req)
	res := rw.Result()
	require.Equal(t, http.StatusOK, res.StatusCode)
	var m map[string]string
	_ = json.NewDecoder(res.Body).Decode(&m)
	token := m["token"]
	_, err := jwt.Parse(token, func(t *jwt.Token) (interface{}, error) { return []byte("testsecret"), nil })
	require.NoError(t, err)
}

// Adapter to satisfy the service constructor without importing repository package
// keeping tests self-contained

type servicesToRepoAdapter fakeUserRepo

func (a *servicesToRepoAdapter) Create(ctx context.Context, u *models.User) error {
	return (*fakeUserRepo)(a).Create(ctx, u)
}
func (a *servicesToRepoAdapter) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return (*fakeUserRepo)(a).GetByEmail(ctx, email)
}
func (a *servicesToRepoAdapter) GetByID(ctx context.Context, id int64) (*models.User, error) {
	return nil, nil
}
