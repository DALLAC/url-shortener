package linkService

import (
	"context"
	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *LinkService) GetLinkByShortCode(ctx context.Context, shortCode string) (*models.LinkInfo, error) {
	return s.linkStorage.GetLinkByShortCode(ctx, shortCode)
}
