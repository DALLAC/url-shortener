package link_service_api

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/pb/link_api"
)

func (s *LinkServiceAPI) UpsertSubscription(ctx context.Context, req *link_api.UpsertSubscriptionRequest) (*link_api.UpsertSubscriptionResponse, error) {
	subscription := &models.Subscription{
		UserID: req.GetUserId(),
		PlanID: req.GetPlanId(),
	}

	if err := s.linkService.UpsertSubscription(ctx, subscription); err != nil {
		return &link_api.UpsertSubscriptionResponse{}, err
	}

	return &link_api.UpsertSubscriptionResponse{}, nil
}
