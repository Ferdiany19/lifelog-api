package budgets

import (
 "context"
 "errors"
 "net/http"
 "net/http/httptest"
 "testing"
 "time"
 "github.com/jackc/pgx/v5"
 "github.com/yaabunayaa/lifelog/backend/internal/categories"
)
type fakeCategoryLookup struct{items map[int64]categories.Category}
func(f fakeCategoryLookup)Get(_ context.Context,u,id int64)(categories.Category,error){x,ok:=f.items[id];if !ok||x.UserID!=u{return categories.Category{},pgx.ErrNoRows};return x,nil}
type fakeRepo struct{items map[int64]Budget;next int64; versions map[int64][]string}
func newRepo()*fakeRepo{return &fakeRepo{items:map[int64]Budget{},next:1,versions:map[int64][]string{}}}
func(f *fakeRepo)Create(_ context.Context,u int64,b Budget)(Budget,error){b.ID=f.next;b.UserID=u;f.next++;f.items[b.ID]=b;f.versions[b.ID]=[]string{b.Amount};return b,nil}
func(f *fakeRepo)List(_ context.Context,u int64,_ *time.Time)(out []Budget,e error){for _,b:=range f.items{if b.UserID==u{out=append(out,b)}};return}
func(f *fakeRepo)Get(_ context.Context,u,id int64)(Budget,error){b,ok:=f.items[id];if !ok||b.UserID!=u{return Budget{},pgx.ErrNoRows};return b,nil}
func(f *fakeRepo)AddVersion(_ context.Context,u,id int64,a string,_ time.Time)(Budget,error){b,e:=f.Get(context.Background(),u,id);if e!=nil{return Budget{},e};b.Amount=a;f.items[id]=b;f.versions[id]=append(f.versions[id],a);return b,nil}
func(f *fakeRepo)End(_ context.Context,u,id int64,d time.Time)error{b,e:=f.Get(context.Background(),u,id);if e!=nil{return e};b.EndsOn=&d;f.items[id]=b;return nil}
func(f *fakeRepo)Summary(_ context.Context,_ int64,_ time.Time)([]SummaryItem,error){return nil,nil}
func testService()(*Service,*fakeRepo){r:=newRepo();return NewService(r,fakeCategoryLookup{map[int64]categories.Category{1:{ID:1,UserID:10,Type:"EXPENSE"},2:{ID:2,UserID:10,Type:"INCOME"}}}),r}
func validInput()BudgetInput{return BudgetInput{CategoryID:1,PeriodType:"DAILY",Amount:"50000",StartsOn:"2026-08-01"}}
func TestCreateAndValidateBudget(t *testing.T){s,_:=testService();b,e:=s.Create(context.Background(),10,validInput());if e!=nil||b.Amount!="50000.00"{t.Fatalf("create: %+v %v",b,e)};if _,e=s.Create(context.Background(),10,BudgetInput{CategoryID:2,PeriodType:"DAILY",Amount:"1",StartsOn:"2026-08-01"});!errors.Is(e,ErrCategoryNotExpense){t.Fatalf("income category: %v",e)};if _,e=s.Create(context.Background(),10,BudgetInput{CategoryID:1,PeriodType:"YEARLY",Amount:"1",StartsOn:"2026-08-01"});!errors.Is(e,ErrInvalidInput){t.Fatalf("period: %v",e)}}
func TestVersionIsProspectiveAndEnd(t *testing.T){s,r:=testService();b,_:=s.Create(context.Background(),10,validInput());changed,e:=s.Update(context.Background(),10,b.ID,BudgetUpdateInput{Amount:"60000",EffectiveFrom:"2026-08-03"});if e!=nil||changed.Amount!="60000.00"||len(r.versions[b.ID])!=2{t.Fatalf("version: %+v %v",changed,e)};if e=s.End(context.Background(),10,b.ID,EndInput{EndsOn:"2026-08-10"});e!=nil||r.items[b.ID].EndsOn==nil{t.Fatalf("end: %v",e)}}
func TestBudgetHandlerRequiresAuthentication(t *testing.T){s,_:=testService();h:=NewHandler(s,nil);req:=httptest.NewRequest(http.MethodGet,"/api/v1/budgets",nil);res:=httptest.NewRecorder();h.List(res,req);if res.Code!=http.StatusUnauthorized{t.Fatalf("status %d",res.Code)}}
