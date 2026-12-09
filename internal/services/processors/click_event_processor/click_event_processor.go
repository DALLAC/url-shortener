package clickEventProcessor

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

type ClickService interface {
	UpdateClickStats(ctx context.Context, event *models.ClickEvent) error
}

type ClickEventProcessor struct {
	clickService ClickService
}

func NewClickEventProcessor(clickService ClickService) *ClickEventProcessor {
	return &ClickEventProcessor{
		clickService: clickService,
	}
}
