package transfers

import (
	"context"
	"errors"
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
	items       map[int64]map[int64]Transfer
	nextID      int64
	createErr   error
	createCalls int
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{items: make(map[int64]map[int64]Transfer), nextID: 1}
}

func (r *fakeRepository) Create(_ context.Context, userID int64, transfer Transfer) (Transfer, error) {
	r.createCalls++
	if r.createErr != nil {
		return Transfer{}, r.createErr
	}
	if r.items[userID] == nil {
		r.items[userID] = make(map[int64]Transfer)
	}
	transfer.ID = r.nextID
	r.nextID++
	transfer.UserID = userID
	transfer.CreatedAt = time.Now()
	transfer.UpdatedAt = transfer.CreatedAt
	r.items[userID][transfer.ID] = transfer
	return transfer, nil
}

func (r *fakeRepository) Get(_ context.Context, userID, transferID int64) (Transfer, error) {
	transfer, ok := r.items[userID][transferID]
	if !ok {
		return Transfer{}, pgx.ErrNoRows
	}
	return transfer, nil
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
	router.Post("/api/v1/transfers", handler.Create)
	router.Get("/api/v1/transfers/{id}", handler.Get)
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

func validTransferBody() string {
	return `{"source_account_id":1,"destination_account_id":2,"amount":"500000.00","transaction_date":"2026-08-19","description":"Move savings"}`
}

func TestSuccessfulTransferAndRead(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	createRecorder := httptest.NewRecorder()
	router.ServeHTTP(createRecorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/transfers", validTransferBody(), 10))
	if createRecorder.Code != http.StatusCreated || !strings.Contains(createRecorder.Body.String(), `"type":"TRANSFER"`) {
		t.Fatalf("create response: %d %s", createRecorder.Code, createRecorder.Body.String())
	}
	getRecorder := httptest.NewRecorder()
	router.ServeHTTP(getRecorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/transfers/1", "", 10))
	if getRecorder.Code != http.StatusOK || !strings.Contains(getRecorder.Body.String(), `"source_account_id":1`) || !strings.Contains(getRecorder.Body.String(), `"destination_account_id":2`) {
		t.Fatalf("get response: %d %s", getRecorder.Code, getRecorder.Body.String())
	}
}

func TestTransferValidation(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	for name, body := range map[string]string{
		"same account":   `{"source_account_id":1,"destination_account_id":1,"amount":"10.00","transaction_date":"2026-08-19"}`,
		"invalid amount": `{"source_account_id":1,"destination_account_id":2,"amount":"0","transaction_date":"2026-08-19"}`,
	} {
		t.Run(name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/transfers", body, 10))
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
			}
		})
	}
}

func TestTransferAccountOwnership(t *testing.T) {
	repository, tokens, router := newTestHandler(t)
	repository.createErr = ErrInvalidAccounts
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/transfers", validTransferBody(), 10))
	if recorder.Code != http.StatusBadRequest || repository.createCalls != 1 {
		t.Fatalf("ownership response: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestTransferRollbackFailureDoesNotPersist(t *testing.T) {
	repository := newFakeRepository()
	repository.createErr = errors.New("simulated insert failure")
	service := NewService(repository)
	_, err := service.Create(context.Background(), 10, TransferInput{
		SourceAccountID:      1,
		DestinationAccountID: 2,
		Amount:               "10.00",
		TransactionDate:      "2026-08-19",
	})
	if err == nil || len(repository.items) != 0 {
		t.Fatalf("failed transfer was persisted: err=%v items=%v", err, repository.items)
	}
}

func TestTransferDoesNotBecomeIncomeOrExpense(t *testing.T) {
	repository, tokens, router := newTestHandler(t)
	createRecorder := httptest.NewRecorder()
	router.ServeHTTP(createRecorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/transfers", validTransferBody(), 10))
	created := repository.items[10][1]
	if created.Type != "TRANSFER" || created.Amount != "500000.00" {
		t.Fatalf("unexpected transfer: %+v", created)
	}
}

func TestTransferConsistencyAndUnauthorizedAccess(t *testing.T) {
	_, tokens, router := newTestHandler(t)
	createRecorder := httptest.NewRecorder()
	router.ServeHTTP(createRecorder, authenticatedRequest(t, tokens, http.MethodPost, "/api/v1/transfers", validTransferBody(), 10))
	foreignRecorder := httptest.NewRecorder()
	router.ServeHTTP(foreignRecorder, authenticatedRequest(t, tokens, http.MethodGet, "/api/v1/transfers/1", "", 20))
	if foreignRecorder.Code != http.StatusNotFound {
		t.Fatalf("foreign read status = %d, want %d", foreignRecorder.Code, http.StatusNotFound)
	}
	unauthorizedRecorder := httptest.NewRecorder()
	router.ServeHTTP(unauthorizedRecorder, httptest.NewRequest(http.MethodPost, "/api/v1/transfers", strings.NewReader(validTransferBody())))
	if unauthorizedRecorder.Code != http.StatusUnauthorized {
		t.Fatalf("unauthorized status = %d, want %d", unauthorizedRecorder.Code, http.StatusUnauthorized)
	}
}
