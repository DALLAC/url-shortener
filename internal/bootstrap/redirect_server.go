package bootstrap

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/DALLAC/url-shortener/internal/api/redirect_service_api"
	link_event_consumer "github.com/DALLAC/url-shortener/internal/consumer/link_event_consumer"
	"github.com/go-chi/chi/v5"
)

func RedirectAppRun(api redirect_service_api.RedirectServiceAPI, linkEventConsumer *link_event_consumer.LinkEventConsumer) {
	go linkEventConsumer.Consume(context.Background())

	if err := runRedirectServer(api); err != nil {
		panic(fmt.Errorf("failed to run redirect server: %w", err))
	}
}

func runRedirectServer(api redirect_service_api.RedirectServiceAPI) error {
	r := chi.NewRouter()
	r.Get("/{shortCode}", api.Redirect)

	slog.Info("Redirect server listening on :8082")
	return http.ListenAndServe(":8082", r)
}
