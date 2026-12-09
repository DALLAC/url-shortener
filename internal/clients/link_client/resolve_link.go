package link_client

import (
	"context"
	"fmt"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/pb/link_api"
)

func (c *LinkClient) ResolveLink(ctx context.Context, shortCode string) (*models.LinkInfo, error) {
	req := &link_api.GetLinkByShortCodeRequest{
		ShortCode: shortCode,
	}
	response, err := c.client.ResolveLink(ctx, req)
	if err != nil {
		return nil, err
	}

	link := response.GetLink()
	if link == nil {
		return nil, fmt.Errorf("Пустой ответ")
	}

	return &models.LinkInfo{
		ID:          link.GetId(),
		UserID:      link.GetUserId(),
		OriginalURL: link.GetOriginalUrl(),
		ShortCode:   link.GetShortCode(),
		IsActive:    link.GetIsActive(),
	}, nil
}
