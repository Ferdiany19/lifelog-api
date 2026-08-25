package transfers

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
)

var (
	ErrNotFound        = errors.New("transfer not found")
	ErrInvalidInput    = errors.New("invalid transfer input")
	ErrSameAccount     = errors.New("transfer accounts must differ")
	ErrInvalidAccounts = errors.New("transfer accounts are invalid")
)

var transferAmountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

type Repository interface {
	Create(context.Context, int64, Transfer) (Transfer, error)
	Get(context.Context, int64, int64) (Transfer, error)
}

type Service struct {
	repository Repository
	validate   *validator.Validate
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, validate: validator.New()}
}

func (s *Service) Create(ctx context.Context, userID int64, input TransferInput) (Transfer, error) {
	transfer, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Transfer{}, err
	}
	if transfer.SourceAccountID == transfer.DestinationAccountID {
		return Transfer{}, ErrSameAccount
	}
	return s.repository.Create(ctx, userID, transfer)
}

func (s *Service) Get(ctx context.Context, userID, transferID int64) (Transfer, error) {
	transfer, err := s.repository.Get(ctx, userID, transferID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Transfer{}, ErrNotFound
	}
	return transfer, err
}

func normalizeAndValidate(validate *validator.Validate, input TransferInput) (Transfer, error) {
	input.Description = strings.TrimSpace(input.Description)
	if err := validate.Struct(input); err != nil {
		return Transfer{}, ErrInvalidInput
	}
	amount, err := normalizeTransferAmount(input.Amount)
	if err != nil {
		return Transfer{}, ErrInvalidInput
	}
	transactionDate, err := parseTransferDate(input.TransactionDate)
	if err != nil {
		return Transfer{}, ErrInvalidInput
	}
	return Transfer{
		SourceAccountID:      input.SourceAccountID,
		DestinationAccountID: input.DestinationAccountID,
		Type:                 "TRANSFER",
		Amount:               amount,
		TransactionDate:      transactionDate,
		Description:          input.Description,
	}, nil
}

func normalizeTransferAmount(value string) (string, error) {
	value = strings.TrimSpace(value)
	if !transferAmountPattern.MatchString(value) {
		return "", errors.New("invalid transfer amount")
	}
	parts := strings.SplitN(value, ".", 2)
	integerPart := strings.TrimLeft(parts[0], "0")
	if integerPart == "" {
		integerPart = "0"
	}
	fractionalPart := "00"
	if len(parts) == 2 {
		fractionalPart = parts[1]
		if len(fractionalPart) == 1 {
			fractionalPart += "0"
		}
	}
	if integerPart == "0" && fractionalPart == "00" {
		return "", errors.New("transfer amount must be greater than zero")
	}
	if len(integerPart) > 16 {
		return "", errors.New("transfer amount is out of range")
	}
	return integerPart + "." + fractionalPart, nil
}

func parseTransferDate(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if parsed, err := time.Parse(time.RFC3339, value); err == nil {
		return parsed.UTC(), nil
	}
	return time.ParseInLocation("2006-01-02", value, time.UTC)
}

func ParseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid transfer ID")
	}
	return id, nil
}
