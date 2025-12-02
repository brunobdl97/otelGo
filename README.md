# OTEL Go Microservices

## Overview
This repo hosts two Go services that expose a "temperature by CEP" workflow. Service A receives a CEP via `POST /api/v1/cep` (JSON body), validates the input, and proxies the request to Service B. Service B looks up the CEP in ViaCEP, fetches current weather data from WeatherAPI, and returns Celsius/Fahrenheit/Kelvin plus the city. Both services are instrumented with OpenTelemetry, reporting traces through an OTLP collector into Zipkin.

## Architecture & Stack
- **Language/Frameworks:** Go 1.25, Chi router, standard library HTTP clients.
- **Observability:** `go.opentelemetry.io/otel`, OTLP gRPC exporter, OpenTelemetry Collector, Zipkin UI.
- **External APIs:** ViaCEP for address lookup, WeatherAPI for temperature data.
- **Containerization:** Dockerfiles per service and `docker-compose.yml` orchestrating both services, the collector, and Zipkin.

## Local Setup
1. Ensure Docker, Docker Compose, and Go 1.25+ are installed.
2. Export required env vars if running services outside Compose:
   ```bash
   export SERVICE_B_URL=http://localhost:8081
   export OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4317
   export OTEL_SERVICE_NAME=service-a
   export VIACEP_BASE_URL=https://viacep.com.br/ws
   export WEATHER_API_URL=https://api.weatherapi.com/v1/current.json
   export WEATHER_API_KEY=<your-key>
   ```

## Running the Stack
- **Via Docker Compose (recommended):**
  ```bash
  docker compose up --build
  ```
  Exposes Service A on `:8080`, Service B on `:8081`, OTLP collector on `:4317`, and Zipkin UI on `http://localhost:9411`.
- **Direct Go execution (single service):**
  ```bash
  cd service-a && go run ./cmd/server
  cd service-b && go run ./cmd/server
  ```

## Usage
Call Service A with a CEP:
```bash
curl -X POST http://localhost:8080/api/v1/cep \
  -H 'Content-Type: application/json' \
  -d '{"cep":"01001000"}'
```
Successful responses look like:
```json
{"temp_C":28.5,"temp_F":83.3,"temp_K":301.6,"city":"São Paulo"}
```
Errors:
- Invalid CEP (non-8 digits): HTTP 422 `invalid zipcode`
- CEP not found: HTTP 404 `can not find zipcode`

## Testing
Run module tests separately:
```bash
cd service-a && go test ./...
cd service-b && go test ./...
```
Unit tests cover CEP validation and weather conversions; add new tests alongside the code in `*_test.go` files.

## Observability & Tracing
- Both services initialize OTEL exporters via `OTEL_EXPORTER_OTLP_ENDPOINT` and `OTEL_SERVICE_NAME`.
- `otel-collector-config.yaml` receives OTLP traces on `0.0.0.0:4317`, batches them, and exports to Zipkin (plus the debug exporter for stdout).
- After invoking Service A, open `http://localhost:9411` to inspect the distributed trace linking Service A → Service B → ViaCEP → WeatherAPI. Each span includes attributes like CEP/city, HTTP status, and timing.
