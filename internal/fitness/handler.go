package fitness

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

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
func userID(r *http.Request) (int64, bool) { return auth.UserIDFromContext(r.Context()) }
func (h *Handler) List(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(r)
	if !ok {
		h.error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	result, err := h.service.List(r.Context(), id)
	if err != nil {
		h.internal(w, "list measurements failed", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": result.Items, "analytics": result.WeightTrend})
}
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) { h.mutate(w, r, 0, false) }
func (h *Handler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		h.error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid measurement ID")
		return
	}
	h.mutate(w, r, id, true)
}
func (h *Handler) mutate(w http.ResponseWriter, r *http.Request, id int64, update bool) {
	uid, ok := userID(r)
	if !ok {
		h.error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	var input MeasurementInput
	if decodeJSON(w, r, &input) != nil {
		h.error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid request")
		return
	}
	var m Measurement
	var err error
	if update {
		m, err = h.service.Update(r.Context(), uid, id, input)
	} else {
		m, err = h.service.Create(r.Context(), uid, input)
	}
	if err != nil {
		h.handleError(w, err)
		return
	}
	status := http.StatusCreated
	if update {
		status = http.StatusOK
	}
	writeJSON(w, status, map[string]any{"success": true, "data": m})
}
func (h *Handler) Get(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		h.error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		h.error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid measurement ID")
		return
	}
	m, err := h.service.Get(r.Context(), uid, id)
	if err != nil {
		h.handleError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": m})
}
func (h *Handler) Delete(w http.ResponseWriter, r *http.Request) {
	uid, ok := userID(r)
	if !ok {
		h.error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authentication required")
		return
	}
	id, err := parseID(chi.URLParam(r, "id"))
	if err != nil {
		h.error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid measurement ID")
		return
	}
	if err = h.service.Delete(r.Context(), uid, id); err != nil {
		h.handleError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
func (h *Handler) handleError(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrInvalidInput) {
		h.error(w, http.StatusBadRequest, "VALIDATION_ERROR", "Invalid body measurement data")
	} else if errors.Is(err, ErrNotFound) {
		h.error(w, http.StatusNotFound, "NOT_FOUND", "Measurement not found")
	} else {
		h.internal(w, "fitness request failed", err)
	}
}
func (h *Handler) internal(w http.ResponseWriter, msg string, err error) {
	h.logger.Error(msg, "error", err)
	h.error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
}
func (h *Handler) error(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"success": false, "error": map[string]string{"code": code, "message": msg}})
}
func parseID(value string) (int64, error) {
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid ID")
	}
	return id, nil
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
		return errors.New("multiple JSON values")
	}
	return nil
}
func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
