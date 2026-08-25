package accounts

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("account not found")
var ErrInvalidInput = errors.New("invalid account input")

var validAccountTypes = map[string]struct{}{
	"CASH": {}, "BANK": {}, "EWALLET": {}, "CREDIT_CARD": {}, "INVESTMENT": {}, "OTHER": {},
}

var moneyPattern = regexp.MustCompile(`^-?[0-9]+(\.[0-9]{1,2})?$`)

type Repository interface {
	Create(context.Context, int64, Account) (Account, error)
	List(context.Context, int64, *bool) ([]Account, error)
	Get(context.Context, int64, int64) (Account, error)
	Update(context.Context, int64, int64, Account, *bool) (Account, error)
	Deactivate(context.Context, int64, int64) (Account, error)
}

type Service struct {
	repository Repository
	validate   *validator.Validate
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, validate: validator.New()}
}

func (s *Service) Create(ctx context.Context, userID int64, input AccountInput) (Account, error) {
	account, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Account{}, err
	}
	return s.repository.Create(ctx, userID, account)
}

func (s *Service) List(ctx context.Context, userID int64, active *bool) ([]Account, error) {
	return s.repository.List(ctx, userID, active)
}

func (s *Service) Get(ctx context.Context, userID, accountID int64) (Account, error) {
	account, err := s.repository.Get(ctx, userID, accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	return account, err
}

func (s *Service) Update(ctx context.Context, userID, accountID int64, input AccountInput) (Account, error) {
	account, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Account{}, err
	}
	updated, err := s.repository.Update(ctx, userID, accountID, account, input.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	return updated, err
}

func (s *Service) Deactivate(ctx context.Context, userID, accountID int64) (Account, error) {
	account, err := s.repository.Deactivate(ctx, userID, accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Account{}, ErrNotFound
	}
	return account, err
}

func normalizeAndValidate(validate *validator.Validate, input AccountInput) (Account, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Type = strings.ToUpper(strings.TrimSpace(input.Type))
	input.Currency = strings.ToUpper(strings.TrimSpace(input.Currency))
	if input.Currency == "" {
		input.Currency = "IDR"
	}
	if input.InitialBalance == "" {
		input.InitialBalance = "0"
	}
	if err := validate.Struct(input); err != nil {
		return Account{}, ErrInvalidInput
	}
	if _, ok := validAccountTypes[input.Type]; !ok {
		return Account{}, ErrInvalidInput
	}
	if len(input.Currency) != 3 || !isUpperASCII(input.Currency) {
		return Account{}, ErrInvalidInput
	}
	initialBalance, err := normalizeMoney(input.InitialBalance)
	if err != nil {
		return Account{}, ErrInvalidInput
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	return Account{
		Name:           input.Name,
		Type:           input.Type,
		Currency:       input.Currency,
		InitialBalance: initialBalance,
		IsActive:       isActive,
	}, nil
}

func normalizeMoney(value string) (string, error) {
	value = strings.TrimSpace(value)
	if !moneyPattern.MatchString(value) {
		return "", errors.New("invalid initial balance")
	}
	negative := strings.HasPrefix(value, "-")
	if negative {
		value = value[1:]
	}
	parts := strings.SplitN(value, ".", 2)
	integerPart := strings.TrimLeft(parts[0], "0")
	if integerPart == "" {
		integerPart = "0"
	}
	if len(integerPart) > 16 {
		return "", errors.New("initial balance is out of range")
	}
	fractionalPart := "00"
	if len(parts) == 2 {
		fractionalPart = parts[1]
		if len(fractionalPart) == 1 {
			fractionalPart += "0"
		}
	}
	if integerPart == "0" && fractionalPart == "00" {
		negative = false
	}
	result := integerPart + "." + fractionalPart
	if negative {
		return "-" + result, nil
	}
	return result, nil
}

func isUpperASCII(value string) bool {
	for _, character := range value {
		if character < 'A' || character > 'Z' {
			return false
		}
	}
	return true
}

func ParseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid account ID")
	}
	return id, nil
}
