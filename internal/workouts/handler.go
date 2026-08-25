package workouts

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/yaabunayaa/lifelog/backend/internal/auth"
)

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func NewHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	filters, err := parseFilters(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid workout filters")
		return
	}
	items, err := h.service.List(r.Context(), userID, filters)
	if err != nil {
		h.internal(w, "list workouts failed", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": items})
}

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) { h.save(w, r, 0, false) }
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	workoutID, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid workout ID")
		return
	}
	h.save(w, r, workoutID, true)
}
func (h *Handler) save(w http.ResponseWriter, r *http.Request, workoutID int64, update bool) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var input WorkoutInput
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request")
		return
	}
	var workout Workout
	var err error
	if update {
		workout, err = h.service.Update(r.Context(), userID, workoutID, input)
	} else {
		workout, err = h.service.Create(r.Context(), userID, input)
	}
	if err != nil {
		h.handleError(w, err)
		return
	}
	status := http.StatusCreated
	if update {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]any{"success": true, "data": workout})
}

func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	workoutID, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid workout ID")
		return
	}
	workout, err := h.service.Get(r.Context(), userID, workoutID)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": workout})
}

func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	workoutID, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid workout ID")
		return
	}
	if err := h.service.Delete(r.Context(), userID, workoutID); err != nil {
		h.handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) ListExercises(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	items, err := h.service.ListExercises(r.Context(), userID)
	if err != nil {
		h.internal(w, "list exercises failed", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": items})
}
func (h *Handler) CreateExercise(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var input ExerciseInput
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request")
		return
	}
	exercise, err := h.service.CreateExercise(r.Context(), userID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": exercise})
}
func (h *Handler) AddSet(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	workoutID, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid workout ID")
		return
	}
	var input WorkoutSetInput
	if decodeJSON(w, r, &input) != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request")
		return
	}
	set, err := h.service.AddSet(r.Context(), userID, workoutID, input)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": set})
}
func (h *Handler) RunningSummary(w http.ResponseWriter, r *http.Request) {
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		writeError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	now := time.Now().UTC()
	year, err := queryInt(r, "year", now.Year())
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid year or month")
		return
	}
	month, err := queryInt(r, "month", int(now.Month()))
	if err != nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid year or month")
		return
	}
	summary, err := h.service.RunningSummary(r.Context(), userID, year, month)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": summary})
}

func (h *Handler) handleError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid workout data")
	case errors.Is(err, ErrInvalidReference):
		writeError(w, http.StatusBadRequest, "INVALID_REFERENCE", "Workout or exercise is invalid")
	case errors.Is(err, ErrNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", "Workout not found")
	default:
		h.internal(w, "workout request failed", err)
	}
}
func (h *Handler) internal(w http.ResponseWriter, message string, err error) {
	h.logger.Error(message, "error", err)
	writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
}

func parseFilters(r *http.Request) (Filters, error) {
	filters := Filters{Type: strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("type")))}
	if filters.Type != "" {
		if _, ok := validTypes[filters.Type]; !ok {
			return Filters{}, ErrInvalidInput
		}
	}
	var err error
	if filters.DateFrom, err = parseDate(r.URL.Query().Get("date_from"), false); err != nil {
		return Filters{}, err
	}
	if filters.DateTo, err = parseDate(r.URL.Query().Get("date_to"), true); err != nil {
		return Filters{}, err
	}
	if filters.DateFrom != nil && filters.DateTo != nil && filters.DateFrom.After(*filters.DateTo) {
		return Filters{}, ErrInvalidInput
	}
	return filters, nil
}
func parseDate(value string, endOfDay bool) (*time.Time, error) {
	if value == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		parsed, err = time.ParseInLocation("2006-01-02", value, time.UTC)
		if err != nil {
			return nil, err
		}
		if endOfDay {
			parsed = parsed.Add(24*time.Hour - time.Nanosecond)
		}
	}
	parsed = parsed.UTC()
	return &parsed, nil
}
func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, ErrInvalidInput
	}
	return id, nil
}
func queryInt(r *http.Request, key string, fallback int) (int, error) {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback, nil
	}
	return strconv.Atoi(value)
}
func decodeJSON(w http.ResponseWriter, r *http.Request, destination any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(destination); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain one JSON object")
	}
	return nil
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{"success": false, "error": map[string]string{"code": code, "message": message}})
}
