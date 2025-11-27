package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"servicea/internal"
	"servicea/internal/telemetry"
)

func main() {
	ctx := context.Background()
	shutdown, err := telemetry.Setup(ctx, "service-a")
	if err != nil {
		log.Fatalf("failed to setup telemetry: %v", err)
	}
	defer func() {
		if err := shutdown(context.Background()); err != nil {
			log.Printf("failed to shutdown telemetry: %v", err)
		}
	}()

	handler := internal.NewGetWeatherHandler()

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/api/v1/cep/{cep}", handler.Handle)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: otelhttp.NewHandler(r, "service-a-router"),
	}

	log.Printf("service-a listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
