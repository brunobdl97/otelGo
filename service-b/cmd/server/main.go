package main

import (
	"context"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"

	"serviceb/internal"
	"serviceb/internal/telemetry"
)

func main() {
	ctx := context.Background()
	shutdown, err := telemetry.Setup(ctx, "service-b")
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
		Addr:    ":8081",
		Handler: otelhttp.NewHandler(r, "service-b-router"),
	}

	log.Printf("service-b listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}
