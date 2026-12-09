package linkService

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/lib/random"
	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *LinkService) CreateLink(ctx context.Context, linkInfo *models.LinkInfo) error {
	const shortCodeLength = 6

	if err := s.validateLinkInfo(linkInfo); err != nil {
		return err
	}
	if err := s.validateQuota(ctx, linkInfo.UserID); err != nil {
		return err
	}

	linkInfo.ShortCode = random.NewRandomString(shortCodeLength)
	linkInfo.IsActive = true

	return s.linkStorage.CreateLink(ctx, linkInfo)
}
