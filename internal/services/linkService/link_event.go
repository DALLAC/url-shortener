package linkService

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *LinkService) produceLinkEvent(ctx context.Context, shortCode string) error {
	event := &models.LinkEvent{
		ShortCode: shortCode,
	}

	return s.linkEventProducer.Produce(ctx, event)
}
