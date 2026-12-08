package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"lab8/internal/handler"
	"lab8/internal/model"
	"lab8/internal/repository"
	"lab8/internal/service"
)

// ---- мок репозитория ----
type mockRepo struct {
	users  map[int64]*model.User
	nextID int64
}

func newMockRepo() *mockRepo {
	return &mockRepo{users: map[int64]*model.User{}, nextID: 1}
}

func (m *mockRepo) Create(_ context.Context, u *model.User) error {
	u.ID = m.nextID
	m.nextID++
	cp := *u
	m.users[u.ID] = &cp
	return nil
}
func (m *mockRepo) GetByID(_ context.Context, id int64) (*model.User, error) {
	u, ok := m.users[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	cp := *u
	return &cp, nil
}
func (m *mockRepo) List(_ context.Context, f model.ListFilter) ([]model.User, int, error) {
	var out []model.User
	for _, u := range m.users {
		out = append(out, *u)
	}
	return out, len(out), nil
}
func (m *mockRepo) Update(_ context.Context, u *model.User) error {
	if _, ok := m.users[u.ID]; !ok {
		return repository.ErrNotFound
	}
	cp := *u
	m.users[u.ID] = &cp
	return nil
}
func (m *mockRepo) Delete(_ context.Context, id int64) error {
	if _, ok := m.users[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.users, id)
	return nil
}

func setupRouter(t *testing.T) (*chi.Mux, *mockRepo) {
	t.Helper()
	repo := newMockRepo()
	svc := service.NewUserService(repo)
	h := handler.NewUserHandler(svc)
	r := chi.NewRouter()
	h.Routes(r)
	return r, repo
}

func TestCreateUser_Success(t *testing.T) {
	r, _ := setupRouter(t)
	body := `{"name":"Alice","email":"alice@example.com","age":30}`
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	var u model.User
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &u))
	assert.Equal(t, "Alice", u.Name)
	assert.NotZero(t, u.ID)
}

func TestCreateUser_ValidationFails(t *testing.T) {
	r, _ := setupRouter(t)
	body := `{"name":"A","email":"not-an-email","age":-1}`
	req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewBufferString(body))
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Contains(t, rec.Body.String(), "validation failed")
}

func TestGetUser_NotFound(t *testing.T) {
	r, _ := setupRouter(t)
	req := httptest.NewRequest(http.MethodGet, "/users/999", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func TestCRUDFlow(t *testing.T) {
	r, _ := setupRouter(t)

	// create
	req := httptest.NewRequest(http.MethodPost, "/users",
		bytes.NewBufferString(`{"name":"Bob","email":"bob@example.com","age":25}`))
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	require.Equal(t, http.StatusCreated, rec.Code)

	var u model.User
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &u))

	// get
	req = httptest.NewRequest(http.MethodGet, "/users/"+itoa(u.ID), nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// update
	req = httptest.NewRequest(http.MethodPut, "/users/"+itoa(u.ID),
		bytes.NewBufferString(`{"name":"Bobby","email":"bobby@example.com","age":26}`))
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusOK, rec.Code)

	// delete
	req = httptest.NewRequest(http.MethodDelete, "/users/"+itoa(u.ID), nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNoContent, rec.Code)

	// get after delete
	req = httptest.NewRequest(http.MethodGet, "/users/"+itoa(u.ID), nil)
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

func itoa(i int64) string {
	return strconv.FormatInt(i, 10)
}