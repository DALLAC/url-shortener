package linkService

import (
	"errors"

	"github.com/DALLAC/url-shortener/internal/models"
	"gotest.tools/v3/assert"
)

func (s *LinkServiceCreateSuite) TestUpdateLinkSuccess() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://example.com",
		ShortCode:   "abc123",
	}

	s.linkStorage.EXPECT().UpdateLink(s.ctx, linkInfo).Return(nil)
	s.linkEventProducer.EXPECT().Produce(s.ctx, &models.LinkEvent{
		ShortCode: linkInfo.ShortCode,
	}).Return(nil)

	err := s.linkService.UpdateLink(s.ctx, linkInfo)

	assert.NilError(s.T(), err)
}

func (s *LinkServiceCreateSuite) TestUpdateLinkStorageError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://example.com",
		ShortCode:   "abc123",
	}
	wantErr := errors.New("error")

	s.linkStorage.EXPECT().UpdateLink(s.ctx, linkInfo).Return(wantErr)

	err := s.linkService.UpdateLink(s.ctx, linkInfo)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *LinkServiceCreateSuite) TestUpdateLinkInvalidURLError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "invalid-url",
		ShortCode:   "abc123",
	}

	err := s.linkService.UpdateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestUpdateLinkEmptyShortCodeError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://example.com",
	}

	err := s.linkService.UpdateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}
