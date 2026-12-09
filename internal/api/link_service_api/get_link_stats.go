package link_service_api

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/pb/link_api"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func (s *LinkServiceAPI) GetLinkStats(ctx context.Context, req *link_api.GetLinkStatsRequest) (*link_api.GetLinkStatsResponse, error) {
	linkInfo, err := s.linkService.GetLinkByShortCode(ctx, req.GetShortCode())
	if err != nil {
		return &link_api.GetLinkStatsResponse{}, err
	}

	response := &link_api.GetLinkStatsResponse{
		ClickCount: linkInfo.ClickCount,
	}
	if linkInfo.LastClickedAt != nil {
		response.LastClickedAt = timestamppb.New(*linkInfo.LastClickedAt)
	}

	return response, nil
}
