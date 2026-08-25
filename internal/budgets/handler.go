package budgets

import (
 "encoding/json"
 "errors"
 "io"
 "log/slog"
 "net/http"
 "time"
 "github.com/go-chi/chi/v5"
 "github.com/yaabunayaa/lifelog/backend/internal/auth"
)
type Handler struct{service *Service;logger *slog.Logger}
func NewHandler(s *Service,l *slog.Logger)*Handler{return &Handler{s,l}}
func(h *Handler) List(w http.ResponseWriter,r *http.Request){u,ok:=auth.UserIDFromContext(r.Context());if !ok{writeError(w,401,"UNAUTHORIZED","Authentication required");return};var on *time.Time;if x:=r.URL.Query().Get("date");x!=""{d,e:=parseDate(x);if e!=nil{writeError(w,400,"VALIDATION_ERROR","Invalid budget date");return};on=&d};items,e:=h.service.List(r.Context(),u,on);if e!=nil{h.internalError(w,"list budgets failed",e);return};writeJSON(w,200,map[string]any{"success":true,"data":items})}
func(h *Handler) Create(w http.ResponseWriter,r *http.Request){u,ok:=auth.UserIDFromContext(r.Context());if !ok{writeError(w,401,"UNAUTHORIZED","Authentication required");return};var in BudgetInput;if decodeJSON(w,r,&in)!=nil{writeError(w,400,"VALIDATION_ERROR","Invalid request");return};b,e:=h.service.Create(r.Context(),u,in);if e!=nil{h.handleServiceError(w,e);return};writeJSON(w,201,map[string]any{"success":true,"data":b})}
func(h *Handler) Get(w http.ResponseWriter,r *http.Request){u,ok:=auth.UserIDFromContext(r.Context());if !ok{writeError(w,401,"UNAUTHORIZED","Authentication required");return};id,e:=ParseID(chi.URLParam(r,"id"));if e!=nil{writeError(w,400,"VALIDATION_ERROR","Invalid budget ID");return};b,e:=h.service.Get(r.Context(),u,id);if e!=nil{h.handleServiceError(w,e);return};writeJSON(w,200,map[string]any{"success":true,"data":b})}
func(h *Handler) Update(w http.ResponseWriter,r *http.Request){u,ok:=auth.UserIDFromContext(r.Context());if !ok{writeError(w,401,"UNAUTHORIZED","Authentication required");return};id,e:=ParseID(chi.URLParam(r,"id"));if e!=nil{writeError(w,400,"VALIDATION_ERROR","Invalid budget ID");return};var in BudgetUpdateInput;if decodeJSON(w,r,&in)!=nil{writeError(w,400,"VALIDATION_ERROR","Invalid request");return};b,e:=h.service.Update(r.Context(),u,id,in);if e!=nil{h.handleServiceError(w,e);return};writeJSON(w,200,map[string]any{"success":true,"data":b})}
func(h *Handler) Delete(w http.ResponseWriter,r *http.Request){u,ok:=auth.UserIDFromContext(r.Context());if !ok{writeError(w,401,"UNAUTHORIZED","Authentication required");return};id,e:=ParseID(chi.URLParam(r,"id"));if e!=nil{writeError(w,400,"VALIDATION_ERROR","Invalid budget ID");return};var in EndInput;if decodeJSON(w,r,&in)!=nil{writeError(w,400,"VALIDATION_ERROR","ends_on is required");return};if e=h.service.End(r.Context(),u,id,in);e!=nil{h.handleServiceError(w,e);return};w.WriteHeader(http.StatusNoContent)}
func(h *Handler) Summary(w http.ResponseWriter,r *http.Request){u,ok:=auth.UserIDFromContext(r.Context());if !ok{writeError(w,401,"UNAUTHORIZED","Authentication required");return};d:=time.Now().In(time.FixedZone("WIB",7*3600));if x:=r.URL.Query().Get("date");x!=""{var e error;d,e=parseDate(x);if e!=nil{writeError(w,400,"VALIDATION_ERROR","Invalid budget date");return}};items,e:=h.service.Summary(r.Context(),u,d);if e!=nil{h.handleServiceError(w,e);return};writeJSON(w,200,map[string]any{"success":true,"data":items})}
func(h *Handler) handleServiceError(w http.ResponseWriter,e error){switch{case errors.Is(e,ErrInvalidInput):writeError(w,400,"VALIDATION_ERROR","Invalid budget data");case errors.Is(e,ErrInvalidCategory),errors.Is(e,ErrCategoryNotExpense):writeError(w,400,"INVALID_CATEGORY","Budget category must be an expense category");case errors.Is(e,ErrNotFound):writeError(w,404,"NOT_FOUND","Budget not found");default:h.internalError(w,"budget request failed",e)}}
func(h *Handler) internalError(w http.ResponseWriter,m string,e error){if h.logger!=nil{h.logger.Error(m,"error",e)};writeError(w,500,"INTERNAL_ERROR","Internal server error")}
func decodeJSON(w http.ResponseWriter,r *http.Request,d any)error{r.Body=http.MaxBytesReader(w,r.Body,1<<20);dec:=json.NewDecoder(r.Body);dec.DisallowUnknownFields();if e:=dec.Decode(d);e!=nil{return e};var extra any;if e:=dec.Decode(&extra);!errors.Is(e,io.EOF){return errors.New("one JSON object required")};return nil}
func writeJSON(w http.ResponseWriter,status int,v any){w.Header().Set("Content-Type","application/json");w.WriteHeader(status);_ = json.NewEncoder(w).Encode(v)}
func writeError(w http.ResponseWriter,status int,c,m string){writeJSON(w,status,map[string]any{"success":false,"error":map[string]string{"code":c,"message":m}})}
