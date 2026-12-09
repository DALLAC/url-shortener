package linkService

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *LinkService) UpdateClickStats(ctx context.Context, event *models.ClickEvent) error {
	if err := s.validateClickEvent(event); err != nil {
		return err
	}

	return s.linkStorage.UpdateClickStats(ctx, event)
}
