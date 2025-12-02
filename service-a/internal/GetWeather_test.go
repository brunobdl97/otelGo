package internal

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetWeatherHandler_Handle_InvalidJSON(t *testing.T) {
	handler := &GetWeatherHandler{}

	req := httptest.NewRequest(http.MethodPost, "/api/v1/cep", strings.NewReader("not-json"))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Handle(recorder, req)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, recorder.Code)
	}
}

func TestGetWeatherHandler_Handle_InvalidCep(t *testing.T) {
	handler := &GetWeatherHandler{}

	body := `{"cep":"123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/cep", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()

	handler.Handle(recorder, req)

	if recorder.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status %d, got %d", http.StatusUnprocessableEntity, recorder.Code)
	}
}
