package auth

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

type fakeRepository struct {
	users  map[string]User
	nextID int64
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{users: make(map[string]User), nextID: 1}
}

func (r *fakeRepository) CreateUser(_ context.Context, user User) (User, error) {
	if _, exists := r.users[user.Email]; exists {
		return User{}, ErrEmailExists
	}
	user.ID = r.nextID
	r.nextID++
	r.users[user.Email] = user
	return user, nil
}

func (r *fakeRepository) FindByEmail(_ context.Context, email string) (User, error) {
	user, exists := r.users[email]
	if !exists {
		return User{}, pgx.ErrNoRows
	}
	return user, nil
}

func newTestAuth(t *testing.T) (*Service, *Handler, *TokenManager, *fakeRepository) {
	t.Helper()
	repository := newFakeRepository()
	tokens, err := NewTokenManager("test-secret-that-is-at-least-32-characters-long", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(repository, tokens)
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return service, NewHandler(service, logger), tokens, repository
}

func validRegistrationRequest() RegistrationInput {
	return RegistrationInput{
		Name:     "Example User",
		Email:    " USER@example.com ",
		Password: "StrongPass1",
	}
}

func TestSuccessfulRegistration(t *testing.T) {
	service, _, _, repository := newTestAuth(t)
	user, err := service.Register(context.Background(), validRegistrationRequest())
	if err != nil {
		t.Fatal(err)
	}
	if user.ID != 1 || user.Email != "user@example.com" || user.Name != "Example User" {
		t.Fatalf("unexpected user: %+v", user)
	}
	stored := repository.users["user@example.com"]
	if stored.PasswordHash == validRegistrationRequest().Password || !strings.HasPrefix(stored.PasswordHash, "$argon2id$") {
		t.Fatal("password was not stored as an Argon2id hash")
	}
}

func TestInvalidRegistration(t *testing.T) {
	_, handler, _, repository := newTestAuth(t)
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(`{"name":"Example","email":"bad-email","password":"weak"}`))
	handler.Register(recorder, request)
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
	if len(repository.users) != 0 {
		t.Fatal("invalid registration reached the repository")
	}
}

func TestDuplicateEmailHandling(t *testing.T) {
	_, handler, _, _ := newTestAuth(t)
	first := httptest.NewRecorder()
	handler.Register(first, httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"name":"Example","email":"user@example.com","password":"StrongPass1"}`)))
	second := httptest.NewRecorder()
	handler.Register(second, httptest.NewRequest(http.MethodPost, "/register", strings.NewReader(`{"name":"Other","email":"USER@example.com","password":"StrongPass1"}`)))
	if second.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", second.Code, http.StatusConflict)
	}
	if strings.Contains(second.Body.String(), "password_hash") {
		t.Fatal("duplicate response exposed password hash")
	}
}

func TestSuccessfulLogin(t *testing.T) {
	service, handler, tokens, _ := newTestAuth(t)
	if _, err := service.Register(context.Background(), validRegistrationRequest()); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.Login(recorder, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"USER@example.com","password":"StrongPass1"}`)))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if !strings.Contains(recorder.Body.String(), "access_token") {
		t.Fatal("login response did not contain an access token")
	}
	issuedToken, _, err := tokens.Issue(1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tokens.UserID(issuedToken); err != nil {
		t.Fatal(err)
	}
}

func TestInvalidPassword(t *testing.T) {
	service, handler, _, _ := newTestAuth(t)
	if _, err := service.Register(context.Background(), validRegistrationRequest()); err != nil {
		t.Fatal(err)
	}
	recorder := httptest.NewRecorder()
	handler.Login(recorder, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"user@example.com","password":"WrongPass1"}`)))
	if recorder.Code != http.StatusUnauthorized || !strings.Contains(recorder.Body.String(), "Invalid email or password") {
		t.Fatalf("unexpected invalid-password response: %d %s", recorder.Code, recorder.Body.String())
	}
}

func TestInvalidEmail(t *testing.T) {
	_, handler, _, _ := newTestAuth(t)
	recorder := httptest.NewRecorder()
	handler.Login(recorder, httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"not-an-email","password":"StrongPass1"}`)))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusBadRequest)
	}
}
