package redirectService

import (
	"context"
	"fmt"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *RedirectService) InvalidateLink(ctx context.Context, event *models.LinkEvent) error {
	if event == nil || event.ShortCode == "" {
		return fmt.Errorf("Некорректное событие ссылки")
	}

	return s.redisStorage.DeleteLink(ctx, event.ShortCode)
}
