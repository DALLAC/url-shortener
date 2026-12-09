package clickEventProcessor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/services/processors/click_event_processor/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type ClickEventProcessorSuite struct {
	suite.Suite
	ctx                 context.Context
	clickService        *mocks.ClickService
	clickEventProcessor *ClickEventProcessor
}

func (s *ClickEventProcessorSuite) SetupTest() {
	s.clickService = mocks.NewClickService(s.T())
	s.ctx = context.Background()
	s.clickEventProcessor = NewClickEventProcessor(s.clickService)
}

func (s *ClickEventProcessorSuite) TestHandleSuccess() {
	event := &models.ClickEvent{
		LinkID:    1,
		ClickedAt: time.Now(),
	}

	s.clickService.EXPECT().UpdateClickStats(s.ctx, event).Return(nil)

	err := s.clickEventProcessor.Handle(s.ctx, event)

	assert.NilError(s.T(), err)
}

func (s *ClickEventProcessorSuite) TestHandleServiceError() {
	event := &models.ClickEvent{
		LinkID:    1,
		ClickedAt: time.Now(),
	}
	wantErr := errors.New("error")

	s.clickService.EXPECT().UpdateClickStats(s.ctx, event).Return(wantErr)

	err := s.clickEventProcessor.Handle(s.ctx, event)

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestExampleTestClickProcessorSuite(t *testing.T) {
	suite.Run(t, new(ClickEventProcessorSuite))
}
