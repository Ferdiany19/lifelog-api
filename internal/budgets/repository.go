package budgets

import (
 "context"
 "fmt"
 "time"
 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct{ pool *pgxpool.Pool }
func NewRepository(p *pgxpool.Pool)*PostgresRepository{return &PostgresRepository{p}}

func(r *PostgresRepository) Create(ctx context.Context,u int64,b Budget)(Budget,error){
	tx,e:=r.pool.Begin(ctx);if e!=nil{return Budget{},fmt.Errorf("begin budget: %w",e)};defer tx.Rollback(ctx)
	const q=`INSERT INTO budgets (user_id,category_id,period_type,starts_on,ends_on) VALUES ($1,$2,$3,$4,$5) RETURNING id,user_id,category_id,period_type,starts_on,ends_on,created_at,updated_at`
	var out Budget;e=tx.QueryRow(ctx,q,u,b.CategoryID,b.PeriodType,b.StartsOn,b.EndsOn).Scan(&out.ID,&out.UserID,&out.CategoryID,&out.PeriodType,&out.StartsOn,&out.EndsOn,&out.CreatedAt,&out.UpdatedAt);if e!=nil{return Budget{},fmt.Errorf("create budget: %w",e)}
	e=tx.QueryRow(ctx,`INSERT INTO budget_versions (budget_id,effective_from,amount) VALUES ($1,$2,$3) RETURNING amount`,out.ID,out.StartsOn,b.Amount).Scan(&out.Amount);if e!=nil{return Budget{},fmt.Errorf("create version: %w",e)}
	if e=tx.Commit(ctx);e!=nil{return Budget{},fmt.Errorf("commit budget: %w",e)};return out,nil
}
func(r *PostgresRepository) List(ctx context.Context,u int64,on *time.Time)([]Budget,error){
	const q=`SELECT b.id,b.user_id,b.category_id,b.period_type,b.starts_on,b.ends_on, v.amount,b.created_at,b.updated_at FROM budgets b JOIN LATERAL (SELECT amount FROM budget_versions WHERE budget_id=b.id ORDER BY effective_from DESC,id DESC LIMIT 1) v ON true WHERE b.user_id=$1 AND ($2::date IS NULL OR (b.starts_on <= $2 AND (b.ends_on IS NULL OR b.ends_on >= $2))) ORDER BY b.starts_on DESC,b.id DESC`
	rows,e:=r.pool.Query(ctx,q,u,on);if e!=nil{return nil,fmt.Errorf("list budgets: %w",e)};defer rows.Close();out:=[]Budget{};for rows.Next(){var b Budget;if e=rows.Scan(&b.ID,&b.UserID,&b.CategoryID,&b.PeriodType,&b.StartsOn,&b.EndsOn,&b.Amount,&b.CreatedAt,&b.UpdatedAt);e!=nil{return nil,e};out=append(out,b)};return out,rows.Err()
}
func(r *PostgresRepository) Get(ctx context.Context,u,id int64)(Budget,error){const q=`SELECT b.id,b.user_id,b.category_id,b.period_type,b.starts_on,b.ends_on,v.amount,b.created_at,b.updated_at FROM budgets b JOIN LATERAL (SELECT amount FROM budget_versions WHERE budget_id=b.id ORDER BY effective_from DESC,id DESC LIMIT 1) v ON true WHERE b.id=$1 AND b.user_id=$2`;var b Budget;e:=r.pool.QueryRow(ctx,q,id,u).Scan(&b.ID,&b.UserID,&b.CategoryID,&b.PeriodType,&b.StartsOn,&b.EndsOn,&b.Amount,&b.CreatedAt,&b.UpdatedAt);return b,e}
func(r *PostgresRepository) AddVersion(ctx context.Context,u,id int64,amount string,effective time.Time)(Budget,error){
	tx,e:=r.pool.Begin(ctx);if e!=nil{return Budget{},e};defer tx.Rollback(ctx);var starts time.Time;var ends *time.Time;e=tx.QueryRow(ctx,`SELECT starts_on,ends_on FROM budgets WHERE id=$1 AND user_id=$2 FOR UPDATE`,id,u).Scan(&starts,&ends);if e!=nil{return Budget{},e};if effective.Before(starts)||(ends!=nil&&effective.After(*ends)){return Budget{},fmt.Errorf("effective date outside budget")};_,e=tx.Exec(ctx,`INSERT INTO budget_versions (budget_id,effective_from,amount) VALUES ($1,$2,$3) ON CONFLICT (budget_id,effective_from) DO UPDATE SET amount=EXCLUDED.amount`,id,effective,amount);if e!=nil{return Budget{},e};if e=tx.Commit(ctx);e!=nil{return Budget{},e};return r.Get(ctx,u,id)
}
func(r *PostgresRepository) End(ctx context.Context,u,id int64,ends time.Time)error{tag,e:=r.pool.Exec(ctx,`UPDATE budgets SET ends_on=$3,updated_at=NOW() WHERE id=$1 AND user_id=$2 AND starts_on <= $3`,id,u,ends);if e!=nil{return fmt.Errorf("end budget: %w",e)};if tag.RowsAffected()==0{return pgx.ErrNoRows};return nil}
func(r *PostgresRepository) Summary(ctx context.Context,u int64,target time.Time)([]SummaryItem,error){
	const q=`WITH active AS (
 SELECT b.* FROM budgets b WHERE b.user_id=$1 AND b.starts_on <= $2::date AND (b.ends_on IS NULL OR b.ends_on >= $2::date)
), periods AS (
 SELECT b.id budget_id,b.category_id,b.period_type,
   CASE b.period_type WHEN 'DAILY' THEN gs::date WHEN 'WEEKLY' THEN GREATEST(b.starts_on, date_trunc('week',gs)::date) ELSE GREATEST(b.starts_on,date_trunc('month',gs)::date) END period_start,
   CASE b.period_type WHEN 'DAILY' THEN gs::date WHEN 'WEEKLY' THEN (date_trunc('week',gs)::date+6) ELSE ((date_trunc('month',gs)::date+interval '1 month - 1 day')::date) END period_end
 FROM active b CROSS JOIN LATERAL generate_series(b.starts_on,$2::date,interval '1 day') gs
 GROUP BY b.id,b.category_id,b.period_type,b.starts_on,gs
), distinct_periods AS (
 SELECT DISTINCT ON (budget_id,period_start) * FROM periods ORDER BY budget_id,period_start
), valued AS (
 SELECT p.*, (SELECT v.amount FROM budget_versions v WHERE v.budget_id=p.budget_id AND v.effective_from<=p.period_start ORDER BY v.effective_from DESC LIMIT 1) amount
 FROM distinct_periods p
), spend AS (
 SELECT v.*,COALESCE((SELECT SUM(t.amount) FROM transactions t WHERE t.user_id=$1 AND t.category_id=v.category_id AND t.transaction_type='EXPENSE' AND (t.transaction_date AT TIME ZONE 'Asia/Jakarta')::date BETWEEN v.period_start AND LEAST(v.period_end,$2::date)),0::numeric) spent
 FROM valued v
), calculated AS (
 SELECT s.*, CASE WHEN period_type='MONTHLY' THEN 0::numeric ELSE COALESCE(SUM(amount-spent) OVER (PARTITION BY budget_id ORDER BY period_start ROWS BETWEEN UNBOUNDED PRECEDING AND 1 PRECEDING),0::numeric) END carry
 FROM spend s
)
SELECT c.budget_id,c.category_id,cat.name,c.period_type,c.period_start::text,c.period_end::text,c.amount,c.carry,c.spent,(c.amount+c.carry),((c.amount+c.carry)-c.spent),ROUND(c.spent/NULLIF(c.amount+c.carry,0)*100,2)
FROM calculated c JOIN active b ON b.id=c.budget_id JOIN categories cat ON cat.id=c.category_id AND cat.user_id=b.user_id
WHERE c.period_start <= $2::date AND c.period_end >= $2::date ORDER BY cat.name,c.period_type,c.budget_id`
	rows,e:=r.pool.Query(ctx,q,u,target);if e!=nil{return nil,fmt.Errorf("summary budgets: %w",e)};defer rows.Close();out:=[]SummaryItem{};for rows.Next(){var x SummaryItem;if e=rows.Scan(&x.BudgetID,&x.CategoryID,&x.CategoryName,&x.PeriodType,&x.PeriodStart,&x.PeriodEnd,&x.BudgetAmount,&x.CarryOver,&x.Spent,&x.Available,&x.Remaining,&x.PercentageUsed);e!=nil{return nil,fmt.Errorf("scan summary: %w",e)};out=append(out,x)};return out,rows.Err()
}
