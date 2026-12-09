package linkService

import (
	"context"
	"fmt"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *LinkService) UpdateLink(ctx context.Context, linkInfo *models.LinkInfo) error {

	if err := s.validateLinkInfo(linkInfo); err != nil {
		return err
	}
	if linkInfo.ShortCode == "" {
		return fmt.Errorf("Короткий код не предоставлен")
	}

	if err := s.linkStorage.UpdateLink(ctx, linkInfo); err != nil {
		return err
	}

	return s.produceLinkEvent(ctx, linkInfo.ShortCode)
}
