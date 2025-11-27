package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"serviceb/internal/dto/external"
)

type WeatherApi struct {
	httpClient *http.Client
	baseURL    string
	apiKey     string
	tracer     trace.Tracer
}

func NewWeatherApi(client *http.Client) *WeatherApi {
	baseURL := strings.TrimSuffix(os.Getenv("WEATHER_API_URL"), "/")
	if baseURL == "" {
		baseURL = "https://api.weatherapi.com/v1/current.json"
	}
	return &WeatherApi{
		httpClient: client,
		baseURL:    baseURL,
		apiKey:     os.Getenv("WEATHER_API_KEY"),
		tracer:     otel.Tracer("service-b/weatherapi"),
	}
}

func (b *WeatherApi) GetWeather(ctx context.Context, city string) (*external.WeatherApiResponse, error) {
	ctx, span := b.tracer.Start(ctx, "weatherapi.lookup")
	defer span.End()
	span.SetAttributes(attribute.String("app.city", city))

	encodedCity := url.QueryEscape(city)
	formattedPath := fmt.Sprintf("%s?key=%s&q=%s", b.baseURL, b.apiKey, encodedCity)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, formattedPath, nil)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := b.httpClient.Do(req)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}
	defer resp.Body.Close()
	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		err = fmt.Errorf("error fetching weather data: status code %d, body: %s", resp.StatusCode, string(bodyBytes))
		span.RecordError(err)
		return nil, err
	}

	var data external.WeatherApiResponse
	if err = json.Unmarshal(bodyBytes, &data); err != nil {
		span.RecordError(err)
		return nil, err
	}

	return &data, nil
}
