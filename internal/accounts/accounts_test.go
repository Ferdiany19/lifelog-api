package accounts

import (
	"context"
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
	accounts map[int64]map[int64]Account
	nextID   int64
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{accounts: make(map[int64]map[int64]Account), nextID: 1}
}

func (r *fakeRepository) Create(_ context.Context, userID int64, account Account) (Account, error) {
	if r.accounts[userID] == nil {
		r.accounts[userID] = make(map[int64]Account)
	}
	account.ID = r.nextID
	r.nextID++
	account.UserID = userID
	account.CreatedAt = time.Now()
	account.UpdatedAt = account.CreatedAt
	r.accounts[userID][account.ID] = account
	return account, nil
}

func (r *fakeRepository) List(_ context.Context, userID int64, active *bool) ([]Account, error) {
	items := make([]Account, 0)
	for _, account := range r.accounts[userID] {
		if active == nil || account.IsActive == *active {
			items = append(items, account)
		}
	}
	return items, nil
}

func (r *fakeRepository) Get(_ context.Context, userID, accountID int64) (Account, error) {
	account, ok := r.accounts[userID][accountID]
	if !ok {
		return Account{}, pgx.ErrNoRows
	}
	return account, nil
}

func (r *fakeRepository) Update(_ context.Context, userID, accountID int64, account Account, active *bool) (Account, error) {
	existing, ok := r.accounts[userID][accountID]
	if !ok {
		return Account{}, pgx.ErrNoRows
	}
	account.ID = existing.ID
	account.UserID = userID
	account.CreatedAt = existing.CreatedAt
	account.UpdatedAt = time.Now()
	if active == nil {
		account.IsActive = existing.IsActive
	} else {
		account.IsActive = *active
	}
	r.accounts[userID][accountID] = account
	return account, nil
}

func (r *fakeRepository) Deactivate(_ context.Context, userID, accountID int64) (Account, error) {
	account, ok := r.accounts[userID][accountID]
	if !ok {
		return Account{}, pgx.ErrNoRows
	}
	account.IsActive = false
	account.UpdatedAt = time.Now()
	r.accounts[userID][accountID] = account
	return account, nil
}

func newTestHandler(t *testing.T) (*Handler, *fakeRepository, *auth.TokenManager, http.Handler) {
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
	router.Get("/api/v1/accounts", handler.List)
	router.Post("/api/v1/accounts", handler.Create)
	router.Get("/api/v1/accounts/{id}", handler.Get)
	router.Put("/api/v1/accounts/{id}", handler.Update)
	router.Delete("/api/v1/accounts/{id}", handler.Delete)
	return handler, repository, tokens, router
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

func createAccount(t *testing.T, router http.Handler, tokens *auth.TokenManager, userID int64) int64 {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/accounts", `{"name":"Main Bank","type":"bank","currency":"","initial_balance":"1000.5"}`, userID)
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	return 1
}

func TestCreateAccount(t *testing.T) {
	_, repository, tokens, router := newTestHandler(t)
	accountID := createAccount(t, router, tokens, 10)
	account := repository.accounts[10][accountID]
	if account.Type != "BANK" || account.Currency != "IDR" || account.InitialBalance != "1000.50" || !account.IsActive {
		t.Fatalf("unexpected account: %+v", account)
	}
}

func TestGetAndListAccounts(t *testing.T) {
	_, _, tokens, router := newTestHandler(t)
	accountID := createAccount(t, router, tokens, 10)

	getRecorder := httptest.NewRecorder()
	router.ServeHTTP(getRecorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/accounts/1", "", 10))
	if getRecorder.Code != http.StatusOK || !strings.Contains(getRecorder.Body.String(), `"id":1`) {
		t.Fatalf("get response: %d %s", getRecorder.Code, getRecorder.Body.String())
	}

	listRecorder := httptest.NewRecorder()
	router.ServeHTTP(listRecorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/accounts?active=true", "", 10))
	if listRecorder.Code != http.StatusOK || !strings.Contains(listRecorder.Body.String(), `"id":1`) {
		t.Fatalf("list response: %d %s", listRecorder.Code, listRecorder.Body.String())
	}
	if accountID != 1 {
		t.Fatalf("account ID = %d, want 1", accountID)
	}
}

func TestUpdateAccount(t *testing.T) {
	_, repository, tokens, router := newTestHandler(t)
	createAccount(t, router, tokens, 10)
	recorder := httptest.NewRecorder()
	request := authenticatedRequest(t, tokens, http.MethodPut, "/api/v1/accounts/1", `{"name":"Updated","type":"CASH","currency":"USD","initial_balance":"-25.00","is_active":true}`, 10)
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("update status = %d, body = %s", recorder.Code, recorder.Body.String())
	}
	if repository.accounts[10][1].Name != "Updated" || repository.accounts[10][1].InitialBalance != "-25.00" {
		t.Fatalf("account was not updated: %+v", repository.accounts[10][1])
	}
}

func TestAccountOwnershipIsolation(t *testing.T) {
	_, _, tokens, router := newTestHandler(t)
	createAccount(t, router, tokens, 20)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/accounts/1", "", 10))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
}

func TestInvalidAccountType(t *testing.T) {
	_, _, tokens, router := newTestHandler(t)
	recorder := httptest.NewRecorder()
	request := authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/accounts", `{"name":"Invalid","type":"CRYPTO","initial_balance":"0"}`, 10)
	router.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}

func TestUnauthorizedAccountAccess(t *testing.T) {
	_, _, _, router := newTestHandler(t)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/accounts", nil))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}

func TestDeleteDeactivatesAccount(t *testing.T) {
	_, repository, tokens, router := newTestHandler(t)
	createAccount(t, router, tokens, 10)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodDelete, "/api/v1/accounts/1", "", 10))
	if recorder.Code != http.StatusOK || repository.accounts[10][1].IsActive {
		t.Fatalf("delete/deactivate response: %d %s", recorder.Code, recorder.Body.String())
	}
	listRecorder := httptest.NewRecorder()
	router.ServeHTTP(listRecorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/accounts?active=true", "", 10))
	if strings.Contains(listRecorder.Body.String(), `"id":1`) {
		t.Fatal("deactivated account appeared in active list")
	}
}
