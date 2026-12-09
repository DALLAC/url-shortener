package clickEventProcessor

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (p *ClickEventProcessor) Handle(ctx context.Context, event *models.ClickEvent) error {
	return p.clickService.UpdateClickStats(ctx, event)
}
