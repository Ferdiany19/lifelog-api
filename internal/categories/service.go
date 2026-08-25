package categories

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
)

var (
	ErrNotFound           = errors.New("category not found")
	ErrInvalidInput       = errors.New("invalid category input")
	ErrParentNotFound     = errors.New("category parent not found")
	ErrParentTypeMismatch = errors.New("category parent type mismatch")
	ErrHierarchyCycle     = errors.New("category hierarchy cycle")
	ErrHasChildren        = errors.New("category has children")
)

var validCategoryTypes = map[string]struct{}{
	"INCOME":  {},
	"EXPENSE": {},
}

type Repository interface {
	Create(context.Context, int64, Category) (Category, error)
	List(context.Context, int64, *bool) ([]Category, error)
	Get(context.Context, int64, int64) (Category, error)
	Update(context.Context, int64, int64, Category, *bool) (Category, error)
	Deactivate(context.Context, int64, int64) (Category, error)
	WouldCreateCycle(context.Context, int64, int64, int64) (bool, error)
	HasChildren(context.Context, int64, int64) (bool, error)
}

type Service struct {
	repository Repository
	validate   *validator.Validate
}

func NewService(repository Repository) *Service {
	return &Service{repository: repository, validate: validator.New()}
}

func (s *Service) Create(ctx context.Context, userID int64, input CategoryInput) (Category, error) {
	category, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Category{}, err
	}
	if err := s.validateParent(ctx, userID, 0, category.ParentID, category.Type); err != nil {
		return Category{}, err
	}
	return s.repository.Create(ctx, userID, category)
}

func (s *Service) List(ctx context.Context, userID int64, active *bool) ([]Category, error) {
	return s.repository.List(ctx, userID, active)
}

func (s *Service) Get(ctx context.Context, userID, categoryID int64) (Category, error) {
	category, err := s.repository.Get(ctx, userID, categoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return category, err
}

func (s *Service) Update(ctx context.Context, userID, categoryID int64, input CategoryInput) (Category, error) {
	category, err := normalizeAndValidate(s.validate, input)
	if err != nil {
		return Category{}, err
	}
	existing, err := s.repository.Get(ctx, userID, categoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	if err != nil {
		return Category{}, err
	}
	if existing.Type != category.Type {
		hasChildren, childrenErr := s.repository.HasChildren(ctx, userID, categoryID)
		if childrenErr != nil {
			return Category{}, childrenErr
		}
		if hasChildren {
			return Category{}, ErrHasChildren
		}
	}
	if err := s.validateParent(ctx, userID, categoryID, category.ParentID, category.Type); err != nil {
		return Category{}, err
	}
	updated, err := s.repository.Update(ctx, userID, categoryID, category, input.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return updated, err
}

func (s *Service) Deactivate(ctx context.Context, userID, categoryID int64) (Category, error) {
	category, err := s.repository.Deactivate(ctx, userID, categoryID)
	if errors.Is(err, pgx.ErrNoRows) {
		return Category{}, ErrNotFound
	}
	return category, err
}

func (s *Service) validateParent(ctx context.Context, userID, categoryID int64, parentID *int64, categoryType string) error {
	if parentID == nil {
		return nil
	}
	if *parentID <= 0 || *parentID == categoryID {
		return ErrInvalidInput
	}
	parent, err := s.repository.Get(ctx, userID, *parentID)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrParentNotFound
	}
	if err != nil {
		return err
	}
	if parent.Type != categoryType {
		return ErrParentTypeMismatch
	}
	if categoryID != 0 {
		cycle, err := s.repository.WouldCreateCycle(ctx, userID, categoryID, *parentID)
		if err != nil {
			return err
		}
		if cycle {
			return ErrHierarchyCycle
		}
	}
	return nil
}

func normalizeAndValidate(validate *validator.Validate, input CategoryInput) (Category, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.Type = strings.ToUpper(strings.TrimSpace(input.Type))
	input.Icon = strings.TrimSpace(input.Icon)
	if err := validate.Struct(input); err != nil {
		return Category{}, ErrInvalidInput
	}
	if _, ok := validCategoryTypes[input.Type]; !ok {
		return Category{}, ErrInvalidInput
	}
	if input.ParentID != nil && *input.ParentID <= 0 {
		return Category{}, ErrInvalidInput
	}
	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}
	return Category{
		ParentID: input.ParentID,
		Name:     input.Name,
		Type:     input.Type,
		Icon:     input.Icon,
		IsActive: isActive,
	}, nil
}

func ParseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid category ID")
	}
	return id, nil
}
