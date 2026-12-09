package link_service_api

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/pb/link_api"
)

func (s *LinkServiceAPI) UpdateLink(ctx context.Context, req *link_api.UpdateLinkRequest) (*link_api.UpdateLinkResponse, error) {
	linkInfo := &models.LinkInfo{
		UserID:      req.GetUserId(),
		ShortCode:   req.GetShortCode(),
		OriginalURL: req.GetOriginalUrl(),
	}

	if err := s.linkService.UpdateLink(ctx, linkInfo); err != nil {
		return &link_api.UpdateLinkResponse{}, err
	}

	return &link_api.UpdateLinkResponse{}, nil
}
