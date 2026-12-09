package link_service_api

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/pb/link_api"
	proto_models "github.com/DALLAC/url-shortener/internal/pb/models"
)

func (s *LinkServiceAPI) CreateLink(ctx context.Context, req *link_api.CreateLinkByUserIdRequest) (*link_api.CreateLinkByUserIdResponse, error) {
	linkInfo := &models.LinkInfo{
		UserID:      req.GetUserId(),
		OriginalURL: req.GetOriginalUrl(),
	}

	if err := s.linkService.CreateLink(ctx, linkInfo); err != nil {
		return &link_api.CreateLinkByUserIdResponse{}, err
	}

	link := &proto_models.LinkInfo{
		Id:          linkInfo.ID,
		UserId:      linkInfo.UserID,
		OriginalUrl: linkInfo.OriginalURL,
		ShortCode:   linkInfo.ShortCode,
		IsActive:    linkInfo.IsActive,
	}

	return &link_api.CreateLinkByUserIdResponse{Link: link}, nil
}
