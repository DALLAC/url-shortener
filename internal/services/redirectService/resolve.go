package redirectService

import (
	"context"
	"fmt"
	"github.com/DALLAC/url-shortener/internal/models"
	"log/slog"
)

func (s *RedirectService) ResolveLink(ctx context.Context, shortCode string) (*models.LinkInfo, error) {
	link, err := s.redisStorage.GetLinkByShortCode(ctx, shortCode)
	if err == nil && link != nil && link.IsActive {
		s.produceClick(ctx, link)
		return link, nil
	}

	linkInfo, err := s.linkClient.ResolveLink(ctx, shortCode)
	if err != nil {
		return nil, err
	}
	if linkInfo == nil || !linkInfo.IsActive {
		return nil, fmt.Errorf("Ссылка не найдена или не активна")
	}

	if err := s.redisStorage.AddLink(ctx, linkInfo); err != nil {
		slog.Error("Ошибка сохранения ссылки в Redis", "error", err)
	}
	s.produceClick(ctx, linkInfo)
	return linkInfo, nil
}
