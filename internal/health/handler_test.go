package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

type fakePinger struct{ err error }

func (p fakePinger) Ping(context.Context) error { return p.err }

func TestHealthConnected(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewHandler(fakePinger{}).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if got := recorder.Body.String(); got != "{\"application\":\"healthy\",\"postgresql\":\"connected\"}\n" {
		t.Fatalf("body = %q", got)
	}
}

func TestHealthUnavailable(t *testing.T) {
	recorder := httptest.NewRecorder()
	NewHandler(fakePinger{err: errors.New("database unavailable")}).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/health", nil))
	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusServiceUnavailable)
	}
}
