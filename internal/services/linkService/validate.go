package linkService

import (
	"context"
	"fmt"
	"math"
	"net/url"

	"github.com/DALLAC/url-shortener/internal/models"
)

func (s *LinkService) validateLinkInfo(linkInfo *models.LinkInfo) error {
	if linkInfo == nil {
		return fmt.Errorf("Ссылка не предоставлена")
	}
	if linkInfo.OriginalURL == "" {
		return fmt.Errorf("Оригинальная ссылка не предоставлена")
	}
	if linkInfo.UserID == 0 || linkInfo.UserID > math.MaxInt32 {
		return fmt.Errorf("Некорректный ID пользователя")
	}
	if parsedURL, err := url.ParseRequestURI(linkInfo.OriginalURL); err != nil {
		return fmt.Errorf("Некорректная оригинальная ссылка")
	} else if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("Некорректная оригинальная ссылка")
	} else if parsedURL.Host == "" {
		return fmt.Errorf("Некорректная оригинальная ссылка")
	}
	return nil
}

func (s *LinkService) validateQuota(ctx context.Context, userID uint64) error {
	plan, err := s.linkStorage.GetUserPlan(ctx, userID)
	if err != nil {
		return err
	}

	linkCount, err := s.linkStorage.CountUserLinks(ctx, userID)
	if err != nil {
		return err
	}
	if linkCount >= int64(plan.LinkLimit) {
		return fmt.Errorf("Превышен лимит ссылок")
	}

	return nil
}

func (s *LinkService) validateClickEvent(event *models.ClickEvent) error {
	if event == nil {
		return fmt.Errorf("Событие не предоставлено")
	}
	if event.LinkID == 0 {
		return fmt.Errorf("ID ссылки не предоставлен")
	}
	if event.LinkID > math.MaxInt32 {
		return fmt.Errorf("ID ссылки выходит за допустимый диапазон")
	}
	if event.ClickedAt.IsZero() {
		return fmt.Errorf("Время перехода не предоставлено")
	}
	return nil
}

func (s *LinkService) validateSubscription(subscription *models.Subscription) error {
	if subscription == nil {
		return fmt.Errorf("Подписка не предоставлена")
	}
	if subscription.UserID == 0 || subscription.UserID > math.MaxInt32 {
		return fmt.Errorf("Некорректный ID пользователя")
	}
	if subscription.PlanID == 0 || subscription.PlanID > math.MaxInt32 {
		return fmt.Errorf("Некорректный ID тарифа")
	}
	return nil
}

func (s *LinkService) validateDisableLink(linkInfo *models.LinkInfo) error {
	if linkInfo == nil {
		return fmt.Errorf("Ссылка не предоставлена")
	}
	if linkInfo.UserID == 0 || linkInfo.UserID > math.MaxInt32 {
		return fmt.Errorf("Некорректный ID пользователя")
	}
	if linkInfo.ShortCode == "" {
		return fmt.Errorf("Короткий код не предоставлен")
	}
	return nil
}
