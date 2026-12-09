package link_service_api

import (
	"context"
	"log"

	"github.com/DALLAC/url-shortener/internal/pb/link_api"
	proto_models "github.com/DALLAC/url-shortener/internal/pb/models"
)

func (s *LinkServiceAPI) ResolveLink(ctx context.Context, req *link_api.GetLinkByShortCodeRequest) (*link_api.GetLinkByShortCodeResponse, error) {
	log.Printf("Received request with ShortCode: %v", req.ShortCode)

	response, err := s.linkService.GetLinkByShortCode(ctx, req.GetShortCode())
	if err != nil {
		return &link_api.GetLinkByShortCodeResponse{}, err
	}

	link := &proto_models.LinkInfo{
		Id:          response.ID,
		UserId:      response.UserID,
		OriginalUrl: response.OriginalURL,
		ShortCode:   response.ShortCode,
		IsActive:    response.IsActive,
	}

	return &link_api.GetLinkByShortCodeResponse{Link: link}, nil
}
