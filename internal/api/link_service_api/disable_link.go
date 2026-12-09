package link_service_api

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/pb/link_api"
)

func (s *LinkServiceAPI) DisableLink(ctx context.Context, req *link_api.DisableLinkRequest) (*link_api.DisableLinkResponse, error) {
	linkInfo := &models.LinkInfo{
		UserID:    req.GetUserId(),
		ShortCode: req.GetShortCode(),
	}

	if err := s.linkService.DisableLink(ctx, linkInfo); err != nil {
		return &link_api.DisableLinkResponse{}, err
	}

	return &link_api.DisableLinkResponse{}, nil
}
