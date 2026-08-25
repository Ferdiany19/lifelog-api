package categories

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/yaabunayaa/lifelog/backend/internal/auth"
)

type fakeRepository struct {
	categories map[int64]map[int64]Category
	nextID     int64
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{categories: make(map[int64]map[int64]Category), nextID: 1}
}

func (r *fakeRepository) Create(_ context.Context, userID int64, category Category) (Category, error) {
	if r.categories[userID] == nil {
		r.categories[userID] = make(map[int64]Category)
	}
	category.ID = r.nextID
	r.nextID++
	category.UserID = userID
	category.CreatedAt = time.Now()
	category.UpdatedAt = category.CreatedAt
	r.categories[userID][category.ID] = category
	return category, nil
}

func (r *fakeRepository) List(_ context.Context, userID int64, active *bool) ([]Category, error) {
	items := make([]Category, 0)
	for _, category := range r.categories[userID] {
		if active == nil || category.IsActive == *active {
			items = append(items, category)
		}
	}
	return items, nil
}

func (r *fakeRepository) Get(_ context.Context, userID, categoryID int64) (Category, error) {
	category, ok := r.categories[userID][categoryID]
	if !ok {
		return Category{}, pgx.ErrNoRows
	}
	return category, nil
}

func (r *fakeRepository) Update(_ context.Context, userID, categoryID int64, category Category, active *bool) (Category, error) {
	existing, ok := r.categories[userID][categoryID]
	if !ok {
		return Category{}, pgx.ErrNoRows
	}
	category.ID = existing.ID
	category.UserID = userID
	category.CreatedAt = existing.CreatedAt
	category.UpdatedAt = time.Now()
	if active == nil {
		category.IsActive = existing.IsActive
	} else {
		category.IsActive = *active
	}
	r.categories[userID][categoryID] = category
	return category, nil
}

func (r *fakeRepository) Deactivate(_ context.Context, userID, categoryID int64) (Category, error) {
	category, ok := r.categories[userID][categoryID]
	if !ok {
		return Category{}, pgx.ErrNoRows
	}
	category.IsActive = false
	category.UpdatedAt = time.Now()
	r.categories[userID][categoryID] = category
	return category, nil
}

func (r *fakeRepository) WouldCreateCycle(_ context.Context, userID, categoryID, parentID int64) (bool, error) {
	currentID := parentID
	for depth := 0; depth < 100; depth++ {
		if currentID == categoryID {
			return true, nil
		}
		category, ok := r.categories[userID][currentID]
		if !ok || category.ParentID == nil {
			return false, nil
		}
		currentID = *category.ParentID
	}
	return true, nil
}

func (r *fakeRepository) HasChildren(_ context.Context, userID, categoryID int64) (bool, error) {
	for _, category := range r.categories[userID] {
		if category.ParentID != nil && *category.ParentID == categoryID {
			return true, nil
		}
	}
	return false, nil
}

func newTestHandler(t *testing.T) (*fakeRepository, *auth.TokenManager, http.Handler) {
	t.Helper()
	repository := newFakeRepository()
	tokens, err := auth.NewTokenManager("test-secret-that-is-at-least-32-characters-long", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	handler := NewHandler(NewService(repository), logger)
	router := chi.NewRouter()
	router.Use(auth.RequireAuth(tokens))
	router.Get("/api/v1/categories", handler.List)
	router.Post("/api/v1/categories", handler.Create)
	router.Get("/api/v1/categories/{id}", handler.Get)
	router.Put("/api/v1/categories/{id}", handler.Update)
	router.Delete("/api/v1/categories/{id}", handler.Delete)
	return repository, tokens, router
}

func authenticatedRequest(t *testing.T, tokens *auth.TokenManager, method, path, body string, userID int64) *http.Request {
	t.Helper()
	token, _, err := tokens.Issue(userID)
	if err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+token)
	request.Header.Set("Content-Type", "application/json")
	return request
}

func createCategory(t *testing.T, router http.Handler, tokens *auth.TokenManager, userID int64, body string) int64 {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/categories", body, userID))
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	var response struct {
		Data struct {
			ID int64 `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	return response.Data.ID
}

func TestCreateRootAndChildCategory(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	rootID := createCategory(t, router, tokens, 10, `{"name":"Food","type":"expense","icon":"food"}`)
	childID := createCategory(t, router, tokens, 10, `{"name":"Groceries","type":"EXPENSE","parent_id":1}`)
	if rootID != 1 || childID != 2 {
		t.Fatalf("category IDs = %d, %d", rootID, childID)
	}
	getRecorder := httptest.NewRecorder()
	router.ServeHTTP(getRecorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/categories/2", "", 10))
	if getRecorder.Code != http.StatusOK || !strings.Contains(getRecorder.Body.String(), `"parent_id":1`) {
		t.Fatalf("child response: %d %s", getRecorder.Code, getRecorder.Body.String())
	}
}

func TestInvalidParentAndOwnership(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	createCategory(t, router, tokens, 20, `{"name":"Private","type":"EXPENSE"}`)
	for _, test := range []struct {
		name string
		body string
	}{
		{"missing parent", `{"name":"Child","type":"EXPENSE","parent_id":999}`},
		{"foreign parent", `{"name":"Child","type":"EXPENSE","parent_id":1}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/categories", test.body, 10))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestIncompatibleParentType(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	createCategory(t, router, tokens, 10, `{"name":"Salary","type":"INCOME"}`)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/categories", `{"name":"Child","type":"EXPENSE","parent_id":1}`, 10))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestUpdateAndListCategories(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	createCategory(t, router, tokens, 10, `{"name":"Old","type":"EXPENSE"}`)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPut, "/api/v1/categories/1", `{"name":"Updated","type":"EXPENSE","icon":"tag"}`, 10))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), "Updated") {
		t.Fatalf("update response: %d %s", recorder.Code, recorder.Body.String())
	}
	listRecorder := httptest.NewRecorder()
	router.ServeHTTP(listRecorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/categories", "", 10))
	if listRecorder.Code != http.StatusOK || !strings.Contains(listRecorder.Body.String(), "Updated") {
		t.Fatalf("list response: %d %s", listRecorder.Code, listRecorder.Body.String())
	}
}

func TestCategoryOwnershipIsolation(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	createCategory(t, router, tokens, 20, `{"name":"Private","type":"EXPENSE"}`)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/categories/1", "", 10))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestCategoryCycleAndUnauthorizedAccess(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	createCategory(t, router, tokens, 10, `{"name":"Root","type":"EXPENSE"}`)
	createCategory(t, router, tokens, 10, `{"name":"Child","type":"EXPENSE","parent_id":1}`)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPut, "/api/v1/categories/1", `{"name":"Root","type":"EXPENSE","parent_id":2}`, 10))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("cycle status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	unauthorized := httptest.NewRecorder()
	router.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/api/v1/categories", nil))
	if unauthorized.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want %d", unauthorized.Code, http.StatusUnauthorized)
	}
}

func TestCategoryDeletionDeactivates(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	createCategory(t, router, tokens, 10, `{"name":"Food","type":"EXPENSE"}`)
	deleteRecorder := httptest.NewRecorder()
	router.ServeHTTP(deleteRecorder, authenticatedRequest(t, tokens, http.MethodDelete, "/api/v1/categories/1", "", 10))
	if deleteRecorder.Code != http.StatusOK || !strings.Contains(deleteRecorder.Body.String(), `"is_active":false`) {
		t.Fatalf("delete response: %d %s", deleteRecorder.Code, deleteRecorder.Body.String())
	}
	listRecorder := httptest.NewRecorder()
	router.ServeHTTP(listRecorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/categories?active=true", "", 10))
	if strings.Contains(listRecorder.Body.String(), `"id":1`) {
		t.Fatal("deactivated category appeared in active list")
	}
}
