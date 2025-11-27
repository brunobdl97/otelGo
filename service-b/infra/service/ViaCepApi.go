package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"serviceb/internal/dto/external"
)

type ViaCepApi struct {
	httpClient *http.Client
	baseURL    string
	tracer     trace.Tracer
}

var ErrCepNotFound = errors.New("cep not found")

func NewViaCepApi(client *http.Client) *ViaCepApi {
	baseURL := strings.TrimSuffix(os.Getenv("VIACEP_BASE_URL"), "/")
	if baseURL == "" {
		baseURL = "https://viacep.com.br/ws"
	}
	return &ViaCepApi{
		httpClient: client,
		baseURL:    baseURL,
		tracer:     otel.Tracer("service-b/viacep"),
	}
}

func (b *ViaCepApi) GetCep(ctx context.Context, cep string) (*external.ViaCepResponse, error) {
	ctx, span := b.tracer.Start(ctx, "via-cep.lookup")
	defer span.End()
	span.SetAttributes(attribute.String("app.cep", cep))

	formattedPath := fmt.Sprintf("%s/%s/json/", b.baseURL, cep)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, formattedPath, nil)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}

	resp, err := b.httpClient.Do(req)
	if err != nil {
		span.RecordError(err)
		return nil, err
	}
	defer resp.Body.Close()
	span.SetAttributes(attribute.Int("http.status_code", resp.StatusCode))

	if resp.StatusCode == http.StatusNotFound {
		span.RecordError(ErrCepNotFound)
		return nil, ErrCepNotFound
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		err = fmt.Errorf("via cep returned %d: %s", resp.StatusCode, string(body))
		span.RecordError(err)
		return nil, err
	}

	var data external.ViaCepResponse
	if err = json.NewDecoder(resp.Body).Decode(&data); err != nil {
		span.RecordError(err)
		return nil, err
	}

	if data.Erro {
		span.RecordError(ErrCepNotFound)
		return nil, ErrCepNotFound
	}

	return &data, nil
}
