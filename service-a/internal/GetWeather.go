package internal

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"servicea/infra/service"
	"servicea/internal/dto"
)

type GetWeatherHandler struct {
	weatherService *service.WeatherService
}

func NewGetWeatherHandler() *GetWeatherHandler {
	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}
	return &GetWeatherHandler{
		weatherService: service.NewWeatherService(client),
	}
}

func (h *GetWeatherHandler) Handle(w http.ResponseWriter, r *http.Request) {
	var payload dto.CepRequest
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "invalid request payload", http.StatusBadRequest)
		return
	}

	cep, err := NewCep(strings.TrimSpace(payload.Cep))
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	weatherResponse, err := h.weatherService.GetWeather(r.Context(), cep.Get())
	if err != nil {
		var svcErr *service.WeatherServiceError
		if errors.As(err, &svcErr) {
			if svcErr.StatusCode == http.StatusNotFound {
				http.Error(w, "can not find zipcode", http.StatusNotFound)
				return
			}
			http.Error(w, svcErr.Message, svcErr.StatusCode)
			return
		}
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(weatherResponse)
}
