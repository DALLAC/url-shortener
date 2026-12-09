package linkService

import (
	"math"
	"time"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/pkg/errors"
	"gotest.tools/v3/assert"
)

func (s *LinkServiceCreateSuite) TestUpdateClickStatsSuccess() {
	event := &models.ClickEvent{
		LinkID:    1,
		ClickedAt: time.Now(),
	}

	s.linkStorage.EXPECT().UpdateClickStats(s.ctx, event).Return(nil)

	err := s.linkService.UpdateClickStats(s.ctx, event)

	assert.NilError(s.T(), err)
}

func (s *LinkServiceCreateSuite) TestUpdateClickStatsStorageError() {
	event := &models.ClickEvent{
		LinkID:    1,
		ClickedAt: time.Now(),
	}
	wantErr := errors.New("storage error")

	s.linkStorage.EXPECT().UpdateClickStats(s.ctx, event).Return(wantErr)

	err := s.linkService.UpdateClickStats(s.ctx, event)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *LinkServiceCreateSuite) TestUpdateClickStatsNilError() {
	err := s.linkService.UpdateClickStats(s.ctx, nil)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestUpdateClickStatsEmptyLinkIDError() {
	event := &models.ClickEvent{
		ClickedAt: time.Now(),
	}

	err := s.linkService.UpdateClickStats(s.ctx, event)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestUpdateClickStatsInvalidLinkIDError() {
	event := &models.ClickEvent{
		LinkID:    math.MaxInt32 + 1,
		ClickedAt: time.Now(),
	}

	err := s.linkService.UpdateClickStats(s.ctx, event)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestUpdateClickStatsEmptyTimeError() {
	event := &models.ClickEvent{
		LinkID: 1,
	}

	err := s.linkService.UpdateClickStats(s.ctx, event)

	assert.Check(s.T(), err != nil)
}
