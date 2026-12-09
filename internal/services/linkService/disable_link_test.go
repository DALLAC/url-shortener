package linkService

import (
	"errors"
	"math"

	"github.com/DALLAC/url-shortener/internal/models"
	"gotest.tools/v3/assert"
)

func (s *LinkServiceCreateSuite) TestDisableLinkSuccess() {
	linkInfo := &models.LinkInfo{
		UserID:    1,
		ShortCode: "abc123",
	}

	s.linkStorage.EXPECT().DisableLink(s.ctx, linkInfo).Return(nil)
	s.linkEventProducer.EXPECT().Produce(s.ctx, &models.LinkEvent{
		ShortCode: linkInfo.ShortCode,
	}).Return(nil)

	err := s.linkService.DisableLink(s.ctx, linkInfo)

	assert.NilError(s.T(), err)
}

func (s *LinkServiceCreateSuite) TestDisableLinkStorageError() {
	linkInfo := &models.LinkInfo{
		UserID:    1,
		ShortCode: "abc123",
	}
	wantErr := errors.New("error")

	s.linkStorage.EXPECT().DisableLink(s.ctx, linkInfo).Return(wantErr)

	err := s.linkService.DisableLink(s.ctx, linkInfo)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *LinkServiceCreateSuite) TestDisableLinkNilError() {
	err := s.linkService.DisableLink(s.ctx, nil)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestDisableLinkZeroUserIDError() {
	linkInfo := &models.LinkInfo{
		UserID:    0,
		ShortCode: "abc123",
	}

	err := s.linkService.DisableLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestDisableLinkInvalidUserIDError() {
	linkInfo := &models.LinkInfo{
		UserID:    math.MaxInt32 + 1,
		ShortCode: "abc123",
	}

	err := s.linkService.DisableLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestDisableLinkEmptyShortCodeError() {
	linkInfo := &models.LinkInfo{
		UserID: 1,
	}

	err := s.linkService.DisableLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}
