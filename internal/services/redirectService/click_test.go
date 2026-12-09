package redirectService

import (
	"errors"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/stretchr/testify/mock"
)

func (s *RedirectServiceRedirectSuite) TestProduceClickSuccess() {
	linkInfo := &models.LinkInfo{
		ID: 1,
	}

	s.clickEventProducer.EXPECT().Produce(s.ctx, mock.MatchedBy(func(event *models.ClickEvent) bool {
		return event != nil && event.LinkID == linkInfo.ID && !event.ClickedAt.IsZero()
	})).Return(nil).Once()

	s.redirectService.produceClick(s.ctx, linkInfo)
}

func (s *RedirectServiceRedirectSuite) TestProduceClickError() {
	linkInfo := &models.LinkInfo{
		ID: 1,
	}
	wantErr := errors.New("Kafka error")

	s.clickEventProducer.EXPECT().Produce(s.ctx, mock.Anything).Return(wantErr).Once()

	s.redirectService.produceClick(s.ctx, linkInfo)
}
