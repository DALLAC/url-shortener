package redirectService

import (
	"errors"

	"github.com/DALLAC/url-shortener/internal/models"
	"gotest.tools/v3/assert"
)

func (s *RedirectServiceRedirectSuite) TestInvalidateLinkSuccess() {
	event := &models.LinkEvent{
		ShortCode: "abc123",
	}

	s.redisStorage.EXPECT().DeleteLink(s.ctx, event.ShortCode).Return(nil)

	err := s.redirectService.InvalidateLink(s.ctx, event)

	assert.NilError(s.T(), err)
}

func (s *RedirectServiceRedirectSuite) TestInvalidateLinkStorageError() {
	event := &models.LinkEvent{
		ShortCode: "abc123",
	}
	wantErr := errors.New("error")

	s.redisStorage.EXPECT().DeleteLink(s.ctx, event.ShortCode).Return(wantErr)

	err := s.redirectService.InvalidateLink(s.ctx, event)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *RedirectServiceRedirectSuite) TestInvalidateLinkNilError() {
	err := s.redirectService.InvalidateLink(s.ctx, nil)

	assert.Check(s.T(), err != nil)
}

func (s *RedirectServiceRedirectSuite) TestInvalidateLinkEmptyShortCodeError() {
	event := &models.LinkEvent{
		ShortCode: "",
	}

	err := s.redirectService.InvalidateLink(s.ctx, event)

	assert.Check(s.T(), err != nil)
}
