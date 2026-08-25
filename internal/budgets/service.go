package budgets

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"

	"github.com/yaabunayaa/lifelog/backend/internal/categories"
)

var (
	ErrNotFound = errors.New("budget not found")
	ErrInvalidInput = errors.New("invalid budget input")
	ErrInvalidCategory = errors.New("invalid budget category")
	ErrCategoryNotExpense = errors.New("budget category must be expense")
)

var budgetAmountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

type Repository interface {
	Create(context.Context, int64, Budget) (Budget, error)
	List(context.Context, int64, *time.Time) ([]Budget, error)
	Get(context.Context, int64, int64) (Budget, error)
	AddVersion(context.Context, int64, int64, string, time.Time) (Budget, error)
	End(context.Context, int64, int64, time.Time) error
	Summary(context.Context, int64, time.Time) ([]SummaryItem, error)
}

type CategoryLookup interface { Get(context.Context, int64, int64) (categories.Category, error) }
type Service struct { repository Repository; categoryLookup CategoryLookup; validate *validator.Validate }
func NewService(r Repository, c CategoryLookup) *Service { return &Service{r, c, validator.New()} }

func (s *Service) Create(ctx context.Context, userID int64, input BudgetInput) (Budget, error) {
	b, err := normalizeInput(s.validate, input); if err != nil { return Budget{}, err }
	if err = s.validateCategory(ctx, userID, b.CategoryID); err != nil { return Budget{}, err }
	return s.repository.Create(ctx, userID, b)
}
func (s *Service) List(ctx context.Context, userID int64, on *time.Time) ([]Budget, error) { return s.repository.List(ctx, userID, on) }
func (s *Service) Get(ctx context.Context, userID, id int64) (Budget, error) { b,e:=s.repository.Get(ctx,userID,id); if errors.Is(e,pgx.ErrNoRows){return Budget{},ErrNotFound}; return b,e }
func (s *Service) Update(ctx context.Context, userID, id int64, input BudgetUpdateInput) (Budget, error) { a,e:=normalizeBudgetAmount(input.Amount); if e!=nil{return Budget{},ErrInvalidInput}; d,e:=parseDate(input.EffectiveFrom); if e!=nil{return Budget{},ErrInvalidInput}; b,e:=s.repository.AddVersion(ctx,userID,id,a,d); if errors.Is(e,pgx.ErrNoRows){return Budget{},ErrNotFound}; return b,e }
func (s *Service) End(ctx context.Context, userID, id int64, input EndInput) error { d,e:=parseDate(input.EndsOn);if e!=nil{return ErrInvalidInput};e=s.repository.End(ctx,userID,id,d);if errors.Is(e,pgx.ErrNoRows){return ErrNotFound};return e }
func (s *Service) Summary(ctx context.Context,userID int64,date time.Time)([]SummaryItem,error){return s.repository.Summary(ctx,userID,date)}
func(s *Service) validateCategory(ctx context.Context,u,id int64)error{c,e:=s.categoryLookup.Get(ctx,u,id);if errors.Is(e,pgx.ErrNoRows){return ErrInvalidCategory};if e!=nil{return e};if c.Type!="EXPENSE"{return ErrCategoryNotExpense};return nil}
func normalizeInput(v *validator.Validate,in BudgetInput)(Budget,error){if e:=v.Struct(in);e!=nil{return Budget{},ErrInvalidInput};a,e:=normalizeBudgetAmount(in.Amount);if e!=nil{return Budget{},ErrInvalidInput};start,e:=parseDate(in.StartsOn);if e!=nil{return Budget{},ErrInvalidInput};var end *time.Time;if in.EndsOn!=""{x,e:=parseDate(in.EndsOn);if e!=nil||x.Before(start){return Budget{},ErrInvalidInput};end=&x};return Budget{CategoryID:in.CategoryID,PeriodType:in.PeriodType,Amount:a,StartsOn:start,EndsOn:end},nil}
func normalizeBudgetAmount(v string)(string,error){v=strings.TrimSpace(v);if !budgetAmountPattern.MatchString(v){return "",errors.New("invalid")};p:=strings.SplitN(v,".",2);i:=strings.TrimLeft(p[0],"0");if i==""{i="0"};f:="00";if len(p)==2{f=p[1];if len(f)==1{f+="0"}};if i=="0"&&f=="00"||len(i)>16{return "",errors.New("invalid")};return i+"."+f,nil}
func parseDate(v string)(time.Time,error){return time.Parse("2006-01-02",v)}
func ParseID(v string)(int64,error){id,e:=strconv.ParseInt(v,10,64);if e!=nil||id<=0{return 0,errors.New("invalid budget ID")};return id,nil}
