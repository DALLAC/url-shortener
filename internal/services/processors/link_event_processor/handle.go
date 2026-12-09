package linkEventProcessor

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (p *LinkEventProcessor) Handle(ctx context.Context, event *models.LinkEvent) error {
	return p.redirectService.InvalidateLink(ctx, event)
}
