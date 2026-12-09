package linkService

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *LinkService) UpsertSubscription(ctx context.Context, subscription *models.Subscription) error {

	if err := s.validateSubscription(subscription); err != nil {
		return err
	}

	return s.linkStorage.UpsertSubscription(ctx, subscription)
}
