package linkService

import (
	"context"
	"errors"
	"testing"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/services/linkService/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type LinkServiceGetSuite struct {
	suite.Suite
	ctx               context.Context
	linkStorage       *mocks.LinkStorage
	linkService       *LinkService
	linkEventProducer *mocks.LinkEventProducer
}

func (s *LinkServiceGetSuite) SetupTest() {
	s.ctx = context.Background()
	s.linkStorage = mocks.NewLinkStorage(s.T())
	s.linkEventProducer = mocks.NewLinkEventProducer(s.T())
	s.linkService = NewLinkService(s.ctx, s.linkStorage, s.linkEventProducer)
}

func (s *LinkServiceGetSuite) TestGetLinkByShortCodeSuccess() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://original.com",
		ShortCode:   "abc123",
		IsActive:    true,
	}

	s.linkStorage.EXPECT().GetLinkByShortCode(s.ctx, linkInfo.ShortCode).Return(linkInfo, nil)

	gotLinkInfo, err := s.linkService.GetLinkByShortCode(s.ctx, linkInfo.ShortCode)

	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), gotLinkInfo, linkInfo)
}

func (s *LinkServiceGetSuite) TestGetLinkByShortCodeStorageError() {
	wantErr := errors.New("storage error")

	s.linkStorage.EXPECT().GetLinkByShortCode(s.ctx, "abc123").Return(nil, wantErr)

	_, err := s.linkService.GetLinkByShortCode(s.ctx, "abc123")

	assert.ErrorIs(s.T(), err, wantErr)
}

func TestExampleTestGetSuite(t *testing.T) {
	suite.Run(t, new(LinkServiceGetSuite))
}
