package redirectService

import (
	"context"
	"log/slog"
	"time"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *RedirectService) produceClick(ctx context.Context, linkInfo *models.LinkInfo) {
	event := models.ClickEvent{
		LinkID:    linkInfo.ID,
		ClickedAt: time.Now(),
	}

	err := s.clickEventProducer.Produce(ctx, &event)
	if err != nil {
		slog.Error("Ошибка отправки события клика", "error", err)
	}
}
