package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"servicea/internal/dto/external"
)

type WeatherService struct {
	httpClient *http.Client
	baseURL    string
}

func NewWeatherService(client *http.Client) *WeatherService {
	baseURL := strings.TrimSuffix(os.Getenv("SERVICE_B_URL"), "/")
	if baseURL == "" {
		baseURL = "http://localhost:8081"
	}
	return &WeatherService{
		httpClient: client,
		baseURL:    baseURL,
	}
}

func (ws *WeatherService) GetWeather(ctx context.Context, cep string) (*external.WeatherInfoResponse, error) {
	formattedPath := fmt.Sprintf("%s/api/v1/cep/%s", ws.baseURL, cep)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, formattedPath, nil)
	if err != nil {
		return nil, err
	}

	resp, err := ws.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		message := strings.TrimSpace(string(body))
		if message == "" {
			message = http.StatusText(resp.StatusCode)
		}
		return nil, &WeatherServiceError{StatusCode: resp.StatusCode, Message: message}
	}

	var data external.WeatherInfoResponse
	if err = json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return &data, nil
}

type WeatherServiceError struct {
	StatusCode int
	Message    string
}

func (e *WeatherServiceError) Error() string {
	return e.Message
}
