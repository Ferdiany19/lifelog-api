package transactions

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/yaabunayaa/lifelog/backend/internal/accounts"
	"github.com/yaabunayaa/lifelog/backend/internal/auth"
	"github.com/yaabunayaa/lifelog/backend/internal/categories"
)

type fakeTransactionRepository struct {
	items       map[int64]map[int64]Transaction
	nextID      int64
	lastFilters Filters
}

type fakeAccountLookup struct {
	items map[int64]map[int64]accounts.Account
}

func (f fakeAccountLookup) Get(_ context.Context, userID, accountID int64) (accounts.Account, error) {
	account, ok := f.items[userID][accountID]
	if !ok {
		return accounts.Account{}, pgx.ErrNoRows
	}
	return account, nil
}

type fakeCategoryLookup struct {
	items map[int64]map[int64]categories.Category
}

func (f fakeCategoryLookup) Get(_ context.Context, userID, categoryID int64) (categories.Category, error) {
	category, ok := f.items[userID][categoryID]
	if !ok {
		return categories.Category{}, pgx.ErrNoRows
	}
	return category, nil
}

func newFakeTransactionRepository() *fakeTransactionRepository {
	return &fakeTransactionRepository{items: make(map[int64]map[int64]Transaction), nextID: 1}
}

func (f *fakeTransactionRepository) Create(_ context.Context, userID int64, transaction Transaction) (Transaction, error) {
	if f.items[userID] == nil {
		f.items[userID] = make(map[int64]Transaction)
	}
	transaction.ID = f.nextID
	f.nextID++
	transaction.UserID = userID
	transaction.CreatedAt = time.Now()
	transaction.UpdatedAt = transaction.CreatedAt
	f.items[userID][transaction.ID] = transaction
	return transaction, nil
}

func (f *fakeTransactionRepository) List(_ context.Context, userID int64, filters Filters) (ListResult, error) {
	f.lastFilters = filters
	items := make([]Transaction, 0)
	for _, item := range f.items[userID] {
		if filters.DateFrom != nil && item.TransactionDate.Before(*filters.DateFrom) {
			continue
		}
		if filters.DateTo != nil && item.TransactionDate.After(*filters.DateTo) {
			continue
		}
		if filters.AccountID != nil && item.AccountID != *filters.AccountID {
			continue
		}
		if filters.CategoryID != nil && item.CategoryID != *filters.CategoryID {
			continue
		}
		if filters.Type != "" && item.Type != filters.Type {
			continue
		}
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].TransactionDate.Equal(items[j].TransactionDate) {
			return items[i].ID > items[j].ID
		}
		return items[i].TransactionDate.After(items[j].TransactionDate)
	})
	total := int64(len(items))
	start := (filters.Page - 1) * filters.Limit
	if start >= len(items) {
		return ListResult{Items: []Transaction{}, Total: total}, nil
	}
	end := start + filters.Limit
	if end > len(items) {
		end = len(items)
	}
	return ListResult{Items: items[start:end], Total: total}, nil
}

func (f *fakeTransactionRepository) Get(_ context.Context, userID, transactionID int64) (Transaction, error) {
	item, ok := f.items[userID][transactionID]
	if !ok {
		return Transaction{}, pgx.ErrNoRows
	}
	return item, nil
}

func (f *fakeTransactionRepository) Update(_ context.Context, userID, transactionID int64, transaction Transaction) (Transaction, error) {
	existing, ok := f.items[userID][transactionID]
	if !ok {
		return Transaction{}, pgx.ErrNoRows
	}
	transaction.ID = transactionID
	transaction.UserID = userID
	transaction.CreatedAt = existing.CreatedAt
	transaction.UpdatedAt = time.Now()
	f.items[userID][transactionID] = transaction
	return transaction, nil
}

func (f *fakeTransactionRepository) Delete(_ context.Context, userID, transactionID int64) error {
	if _, ok := f.items[userID][transactionID]; !ok {
		return pgx.ErrNoRows
	}
	delete(f.items[userID], transactionID)
	return nil
}

func newTestHandler(t *testing.T) (*fakeTransactionRepository, *auth.TokenManager, http.Handler) {
	t.Helper()
	repository := newFakeTransactionRepository()
	tokens, err := auth.NewTokenManager("test-secret-that-is-at-least-32-characters-long", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	accountLookup := fakeAccountLookup{items: map[int64]map[int64]accounts.Account{
		10: {
			1: {ID: 1, UserID: 10, IsActive: true},
		},
		20: {
			2: {ID: 2, UserID: 20, IsActive: true},
		},
	}}
	categoryLookup := fakeCategoryLookup{items: map[int64]map[int64]categories.Category{
		10: {
			1: {ID: 1, UserID: 10, Type: "EXPENSE", IsActive: true},
			2: {ID: 2, UserID: 10, Type: "INCOME", IsActive: true},
		},
		20: {
			3: {ID: 3, UserID: 20, Type: "EXPENSE", IsActive: true},
		},
	}}
	service := NewService(repository, accountLookup, categoryLookup)
	handler := NewHandler(service, logger)
	router := chi.NewRouter()
	router.Use(auth.RequireAuth(tokens))
	router.Get("/api/v1/transactions", handler.List)
	router.Post("/api/v1/transactions", handler.Create)
	router.Get("/api/v1/transactions/{id}", handler.Get)
	router.Put("/api/v1/transactions/{id}", handler.Update)
	router.Delete("/api/v1/transactions/{id}", handler.Delete)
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

func createTransaction(t *testing.T, router http.Handler, tokens *auth.TokenManager, userID int64, body string) int64 {
	t.Helper()
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/transactions", body, userID))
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

func TestIncomeAndExpenseCreation(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	incomeID := createTransaction(t, router, tokens, 10, `{"account_id":1,"category_id":2,"type":"INCOME","amount":"2500.00","transaction_date":"2026-08-01","description":"Salary"}`)
	expenseID := createTransaction(t, router, tokens, 10, `{"account_id":1,"category_id":1,"type":"EXPENSE","amount":"125.50","transaction_date":"2026-08-02","description":"Food"}`)
	if incomeID != 1 || expenseID != 2 {
		t.Fatalf("transaction IDs = %d, %d", incomeID, expenseID)
	}
}

func TestInvalidAmountAndTransferRejection(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	for name, body := range map[string]string{
		"zero amount": `{"account_id":1,"category_id":1,"type":"EXPENSE","amount":"0","transaction_date":"2026-08-01"}`,
		"transfer":    `{"account_id":1,"category_id":1,"type":"TRANSFER","amount":"10.00","transaction_date":"2026-08-01"}`,
	} {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/transactions", body, 10))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestInvalidReferenceOwnershipAndCategoryType(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	for name, body := range map[string]string{
		"foreign account":  `{"account_id":2,"category_id":1,"type":"EXPENSE","amount":"10.00","transaction_date":"2026-08-01"}`,
		"foreign category": `{"account_id":1,"category_id":3,"type":"EXPENSE","amount":"10.00","transaction_date":"2026-08-01"}`,
		"mismatched type":  `{"account_id":1,"category_id":2,"type":"EXPENSE","amount":"10.00","transaction_date":"2026-08-01"}`,
	} {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/transactions", body, 10))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestListPaginationAndFilters(t *testing.T) {
	repository, tokens, router := newTestHandler(t)
	createTransaction(t, router, tokens, 10, `{"account_id":1,"category_id":1,"type":"EXPENSE","amount":"10.00","transaction_date":"2026-08-01"}`)
	createTransaction(t, router, tokens, 10, `{"account_id":1,"category_id":1,"type":"EXPENSE","amount":"20.00","transaction_date":"2026-08-02"}`)
	createTransaction(t, router, tokens, 10, `{"account_id":1,"category_id":2,"type":"INCOME","amount":"30.00","transaction_date":"2026-08-03"}`)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/transactions?page=2&limit=1&date_from=2026-08-01&date_to=2026-08-02&account_id=1&category_id=1&type=EXPENSE", "", 10))
	if recorder.Code != http.StatusOK || !strings.Contains(recorder.Body.String(), `"total":2`) {
		t.Fatalf("list response: %d %s", recorder.Code, recorder.Body.String())
	}
	if repository.lastFilters.Page != 2 || repository.lastFilters.Limit != 1 || repository.lastFilters.Type != "EXPENSE" {
		t.Fatalf("unexpected filters: %+v", repository.lastFilters)
	}
}

func TestUpdateDeleteAndOwnershipIsolation(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	transactionID := createTransaction(t, router, tokens, 10, `{"account_id":1,"category_id":1,"type":"EXPENSE","amount":"10.00","transaction_date":"2026-08-01"}`)
	updateRecorder := httptest.NewRecorder()
	router.ServeHTTP(updateRecorder, authenticatedRequest(t, tokens, http.MethodPut, "/api/v1/transactions/1", `{"account_id":1,"category_id":1,"type":"EXPENSE","amount":"15.00","transaction_date":"2026-08-02","description":"Updated"}`, 10))
	if updateRecorder.Code != http.StatusOK || !strings.Contains(updateRecorder.Body.String(), "15.00") {
		t.Fatalf("update response: %d %s", updateRecorder.Code, updateRecorder.Body.String())
	}
	foreignGet := httptest.NewRecorder()
	router.ServeHTTP(foreignGet, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/transactions/1", "", 20))
	if foreignGet.Code != http.StatusNotFound {
		t.Fatalf("foreign get status = %d, want %d", foreignGet.Code, http.StatusNotFound)
	}
	deleteRecorder := httptest.NewRecorder()
	router.ServeHTTP(deleteRecorder, authenticatedRequest(t, tokens, http.MethodDelete, "/api/v1/transactions/1", "", 10))
	if transactionID != 1 || deleteRecorder.Code != http.StatusNoContent {
		t.Fatalf("delete response: %d, want %d", deleteRecorder.Code, http.StatusNoContent)
	}
}

func TestUnauthorizedAccess(t *testing.T) {
	_, _, router := newTestHandler(t)
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/transactions", nil))
	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusUnauthorized)
	}
}
