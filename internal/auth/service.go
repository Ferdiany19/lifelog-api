package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
)

var (
	ErrInvalidInput       = errors.New("invalid input")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

type RegistrationInput struct {
	Name     string `validate:"required,min=1,max=100"`
	Email    string `validate:"required,email,max=254"`
	Password string `validate:"required,min=8,max=72"`
}

type LoginInput struct {
	Email    string `validate:"required,email,max=254"`
	Password string `validate:"required,min=8,max=72"`
}

type UserRepository interface {
	CreateUser(context.Context, User) (User, error)
	FindByEmail(context.Context, string) (User, error)
}

type TokenIssuer interface {
	Issue(int64) (string, time.Time, error)
}

type Service struct {
	repository UserRepository
	tokens     TokenIssuer
	validate   *validator.Validate
}

func NewService(repository UserRepository, tokens TokenIssuer) *Service {
	return &Service{repository: repository, tokens: tokens, validate: validator.New()}
}

type AuthenticatedUser struct {
	ID    int64
	Name  string
	Email string
}

type LoginResult struct {
	AccessToken string
	ExpiresAt   time.Time
}

func (s *Service) Register(ctx context.Context, input RegistrationInput) (AuthenticatedUser, error) {
	input.Email = NormalizeEmail(input.Email)
	if err := s.validate.Struct(input); err != nil || !PasswordIsStrong(input.Password) {
		return AuthenticatedUser{}, ErrInvalidInput
	}
	_, err := s.repository.FindByEmail(ctx, input.Email)
	switch {
	case err == nil:
		return AuthenticatedUser{}, ErrEmailExists
	case !errors.Is(err, pgx.ErrNoRows):
		return AuthenticatedUser{}, err
	}

	hash, err := HashPassword(input.Password)
	if err != nil {
		return AuthenticatedUser{}, err
	}
	user, err := s.repository.CreateUser(ctx, User{
		Email:        input.Email,
		PasswordHash: hash,
		DisplayName:  strings.TrimSpace(input.Name),
	})
	if err != nil {
		return AuthenticatedUser{}, err
	}
	return AuthenticatedUser{ID: user.ID, Name: user.DisplayName, Email: user.Email}, nil
}

func (s *Service) Login(ctx context.Context, input LoginInput) (LoginResult, error) {
	input.Email = NormalizeEmail(input.Email)
	if err := s.validate.Struct(input); err != nil {
		return LoginResult{}, ErrInvalidInput
	}

	user, err := s.repository.FindByEmail(ctx, input.Email)
	if errors.Is(err, pgx.ErrNoRows) {
		return LoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}
	if !ComparePassword(user.PasswordHash, input.Password) {
		return LoginResult{}, ErrInvalidCredentials
	}

	token, expiresAt, err := s.tokens.Issue(user.ID)
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{AccessToken: token, ExpiresAt: expiresAt}, nil
}

func NormalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func PasswordIsStrong(password string) bool {
	var hasUpper, hasLower, hasDigit bool
	for _, character := range password {
		switch {
		case character >= 'A' && character <= 'Z':
			hasUpper = true
		case character >= 'a' && character <= 'z':
			hasLower = true
		case character >= '0' && character <= '9':
			hasDigit = true
		}
	}
	return hasUpper && hasLower && hasDigit
}
