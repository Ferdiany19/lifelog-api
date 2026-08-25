package health

import (
	"context"
	"encoding/json"
	"net/http"
)

type Pinger interface {
	Ping(context.Context) error
}

type Handler struct {
	database Pinger
}

func NewHandler(database Pinger) *Handler {
	return &Handler{database: database}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	response := struct {
		Application string `json:"application"`
		PostgreSQL  string `json:"postgresql"`
	}{Application: "healthy", PostgreSQL: "unavailable"}

	if err := h.database.Ping(r.Context()); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, response)
		return
	}

	response.PostgreSQL = "connected"
	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
