package redirect_service_api

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

type RedirectService interface {
	ResolveLink(ctx context.Context, shortCode string) (*models.LinkInfo, error)
	CheckRateLimit(ctx context.Context, ip string) (bool, error)
}

// RedirectServiceAPI обрабатывает http запросы
type RedirectServiceAPI struct {
	redirectService RedirectService
}

func NewRedirectServiceAPI(redirectService RedirectService) *RedirectServiceAPI {
	return &RedirectServiceAPI{
		redirectService: redirectService,
	}
}
