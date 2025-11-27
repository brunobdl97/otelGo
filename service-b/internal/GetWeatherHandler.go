package internal

import (
	"encoding/json"
	"errors"
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"serviceb/infra/service"
)

type GetWeatherHandler struct {
	viaCepService  *service.ViaCepApi
	weatherService *service.WeatherApi
}

func NewGetWeatherHandler() *GetWeatherHandler {
	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}
	return &GetWeatherHandler{
		viaCepService:  service.NewViaCepApi(client),
		weatherService: service.NewWeatherApi(client),
	}
}

func (h *GetWeatherHandler) Handle(w http.ResponseWriter, r *http.Request) {
	cepValue := r.PathValue("cep")
	cep, err := NewCep(cepValue)
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnprocessableEntity)
		return
	}

	ctx := r.Context()
	cepResponse, err := h.viaCepService.GetCep(ctx, cep.Get())
	if err != nil {
		if errors.Is(err, service.ErrCepNotFound) {
			http.Error(w, "can not find zipcode", http.StatusNotFound)
			return
		}
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}

	weatherResponse, err := h.weatherService.GetWeather(ctx, cepResponse.Localidade)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadGateway), http.StatusBadGateway)
		return
	}

	weatherConversion := NewWeather(weatherResponse.Current.TempC)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	temp := WResponse{
		TempC: weatherConversion.Celsius,
		TempF: weatherConversion.Fahrenheit,
		TempK: weatherConversion.Kelvin,
		City:  cepResponse.Localidade,
	}
	json.NewEncoder(w).Encode(temp)
}

type WResponse struct {
	TempC float64 `json:"temp_C"`
	TempF float64 `json:"temp_F"`
	TempK float64 `json:"temp_K"`
	City  string  `json:"city"`
}
