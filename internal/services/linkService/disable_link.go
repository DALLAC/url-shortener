package linkService

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *LinkService) DisableLink(ctx context.Context, linkInfo *models.LinkInfo) error {

	if err := s.validateDisableLink(linkInfo); err != nil {
		return err
	}

	if err := s.linkStorage.DisableLink(ctx, linkInfo); err != nil {
		return err
	}

	return s.produceLinkEvent(ctx, linkInfo.ShortCode)
}
