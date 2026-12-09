package linkEventProcessor

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

type RedirectService interface {
	InvalidateLink(ctx context.Context, event *models.LinkEvent) error
}

type LinkEventProcessor struct {
	redirectService RedirectService
}

func NewLinkEventProcessor(redirectService RedirectService) *LinkEventProcessor {
	return &LinkEventProcessor{
		redirectService: redirectService,
	}
}
