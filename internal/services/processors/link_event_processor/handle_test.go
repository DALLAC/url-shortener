package linkEventProcessor

import (
	"context"
	"errors"
	"testing"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/services/processors/link_event_processor/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type LinkEventProcessorSuite struct {
	suite.Suite
	ctx                context.Context
	redirectService    *mocks.RedirectService
	linkEventProcessor *LinkEventProcessor
}

func (s *LinkEventProcessorSuite) SetupTest() {
	s.redirectService = mocks.NewRedirectService(s.T())
	s.ctx = context.Background()
	s.linkEventProcessor = NewLinkEventProcessor(s.redirectService)
}

func (s *LinkEventProcessorSuite) TestHandleSuccess() {
	event := &models.LinkEvent{
		ShortCode: "abc123",
	}

	s.redirectService.EXPECT().InvalidateLink(s.ctx, event).Return(nil)

	err := s.linkEventProcessor.Handle(s.ctx, event)

	assert.NilError(s.T(), err)
}

func (s *LinkEventProcessorSuite) TestHandleServiceError() {
	event := &models.LinkEvent{
		ShortCode: "abc123",
	}
	wantErr := errors.New("error")

	s.redirectService.EXPECT().InvalidateLink(s.ctx, event).Return(wantErr)

	err := s.linkEventProcessor.Handle(s.ctx, event)

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestExampleTestLinkProcessorSuite(t *testing.T) {
	suite.Run(t, new(LinkEventProcessorSuite))
}
