package transactions

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"

	"github.com/yaabunayaa/lifelog/backend/internal/accounts"
	"github.com/yaabunayaa/lifelog/backend/internal/categories"
)

var (
	ErrNotFound          = errors.New("transaction not found")
	ErrInvalidInput      = errors.New("invalid transaction input")
	ErrInvalidReference  = errors.New("invalid transaction reference")
	ErrCategoryTypeMatch = errors.New("transaction category type mismatch")
)

var validTransactionTypes = map[string]struct{}{
	"INCOME":  {},
	"EXPENSE": {},
}

var amountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

type Repository interface {
	Create(context.Context, int64, Transaction) (Transaction, error)
	List(context.Context, int64, Filters) (ListResult, error)
	Get(context.Context, int64, int64) (Transaction, error)
	Update(context.Context, int64, int64, Transaction) (Transaction, error)
	Delete(context.Context, int64, int64) error
}

type AccountLookup interface {
	Get(context.Context, int64, int64) (accounts.Account, error)
}

type CategoryLookup interface {
	Get(context.Context, int64, int64) (categories.Category, error)
}

type Service struct {
	repository     Repository
	accountLookup  AccountLookup
	categoryLookup CategoryLookup
	validate       *validator.Validate
}

func NewService(repository Repository, accountLookup AccountLookup, categoryLookup CategoryLookup) *Service {
	return &Service{
		repository:     repository,
		accountLookup:  accountLookup,
		categoryLookup: categoryLookup,
		validate:       validator.New(),
	}
}

func (s *Service) Create(ctx context.Context, userID int64, input TransactionInput) (Transaction, error) {
	transaction, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Transaction{}, err
	}
	if err := s.validateReferences(ctx, userID, transaction); err != nil {
		return Transaction{}, err
	}
	return s.repository.Create(ctx, userID, transaction)
}

func (s *Service) List(ctx context.Context, userID int64, filters Filters) (ListResult, error) {
	return s.repository.List(ctx, userID, filters)
}

func (s *Service) Get(ctx context.Context, userID, transactionID int64) (Transaction, error) {
	transaction, err := s.repository.Get(ctx, userID, transactionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	return transaction, err
}

func (s *Service) Update(ctx context.Context, userID, transactionID int64, input TransactionInput) (Transaction, error) {
	transaction, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Transaction{}, err
	}
	if err := s.validateReferences(ctx, userID, transaction); err != nil {
		return Transaction{}, err
	}
	updated, err := s.repository.Update(ctx, userID, transactionID, transaction)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transaction{}, ErrNotFound
	}
	return updated, err
}

func (s *Service) Delete(ctx context.Context, userID, transactionID int64) error {
	err := s.repository.Delete(ctx, userID, transactionID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func (s *Service) validateReferences(ctx context.Context, userID int64, transaction Transaction) error {
	account, err := s.accountLookup.Get(ctx, userID, transaction.AccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidReference
	}
	if err != nil {
		return err
	}
	if account.UserID != 0 && account.UserID != userID {
		return ErrInvalidReference
	}

	category, err := s.categoryLookup.Get(ctx, userID, transaction.CategoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrInvalidReference
	}
	if err != nil {
		return err
	}
	if category.UserID != 0 && category.UserID != userID {
		return ErrInvalidReference
	}
	if category.Type != transaction.Type {
		return ErrCategoryTypeMatch
	}
	return nil
}

func normalizeAndValidate(validate *validator.Validate, input TransactionInput) (Transaction, error) {
	input.Type = strings.ToUpper(strings.TrimSpace(input.Type))
	input.Description = strings.TrimSpace(input.Description)
	if err := validate.Struct(input); err != nil {
		return Transaction{}, ErrInvalidInput
	}
	if _, ok := validTransactionTypes[input.Type]; !ok {
		return Transaction{}, ErrInvalidInput
	}
	amount, err := normalizeAmount(input.Amount)
	if err != nil {
		return Transaction{}, ErrInvalidInput
	}
	transactionDate, err := parseTransactionDate(input.TransactionDate)
	if err != nil {
		return Transaction{}, ErrInvalidInput
	}
	return Transaction{
		AccountID:       input.AccountID,
		CategoryID:      input.CategoryID,
		Type:            input.Type,
		Amount:          amount,
		TransactionDate: transactionDate,
		Description:     input.Description,
	}, nil
}

func normalizeAmount(value string) (string, error) {
	value = strings.TrimSpace(value)
	if !amountPattern.MatchString(value) {
		return "", errors.New("amount must be a positive decimal")
	}
	parts := strings.SplitN(value, ".", 2)
	integerPart := strings.TrimLeft(parts[0], "0")
	if integerPart == "" {
		integerPart = "0"
	}
	if integerPart == "0" {
		fractional := "00"
		if len(parts) == 2 {
			fractional = parts[1]
			if len(fractional) == 1 {
				fractional += "0"
			}
		}
		if fractional == "00" {
			return "", errors.New("amount must be greater than zero")
		}
	}
	if len(integerPart) > 16 {
		return "", errors.New("amount is out of range")
	}
	fractionalPart := "00"
	if len(parts) == 2 {
		fractionalPart = parts[1]
		if len(fractionalPart) == 1 {
			fractionalPart += "0"
		}
	}
	return integerPart + "." + fractionalPart, nil
}

func parseTransactionDate(value string) (time.Time, error) {
	if parsed, err := time.Parse(time.RFC3339, strings.TrimSpace(value)); err == nil {
		return parsed.UTC(), nil
	}
	parsed, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(value), time.UTC)
	return parsed, err
}

func ParseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid transaction ID")
	}
	return id, nil
}
