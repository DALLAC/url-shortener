package linkService

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/services/linkService/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type LinkServiceCreateSuite struct {
	suite.Suite
	ctx               context.Context
	linkStorage       *mocks.LinkStorage
	linkService       *LinkService
	linkEventProducer *mocks.LinkEventProducer
}

func (s *LinkServiceCreateSuite) SetupTest() {
	s.linkStorage = mocks.NewLinkStorage(s.T())
	s.ctx = context.Background()
	s.linkEventProducer = mocks.NewLinkEventProducer(s.T())
	s.linkService = NewLinkService(s.ctx, s.linkStorage, s.linkEventProducer)
}

func (s *LinkServiceCreateSuite) TestCreateSuccess() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://original.com",
	}

	s.linkStorage.EXPECT().GetUserPlan(s.ctx, linkInfo.UserID).Return(&models.Plan{LinkLimit: 2}, nil)
	s.linkStorage.EXPECT().CountUserLinks(s.ctx, linkInfo.UserID).Return(1, nil)
	s.linkStorage.EXPECT().CreateLink(s.ctx, linkInfo).Return(nil)

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.NilError(s.T(), err)
	assert.Equal(s.T(), len(linkInfo.ShortCode), 6)
	assert.Check(s.T(), linkInfo.IsActive)
}

func (s *LinkServiceCreateSuite) TestCreateStorageError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://original.com",
	}
	wantErr := errors.New("error")

	s.linkStorage.EXPECT().GetUserPlan(s.ctx, linkInfo.UserID).Return(&models.Plan{LinkLimit: 2}, nil)
	s.linkStorage.EXPECT().CountUserLinks(s.ctx, linkInfo.UserID).Return(0, nil)
	s.linkStorage.EXPECT().CreateLink(s.ctx, linkInfo).Return(wantErr)

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *LinkServiceCreateSuite) TestCreateFreeQuotaExceeded() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://original.com",
	}

	s.linkStorage.EXPECT().GetUserPlan(s.ctx, linkInfo.UserID).Return(&models.Plan{LinkLimit: 2}, nil)
	s.linkStorage.EXPECT().CountUserLinks(s.ctx, linkInfo.UserID).Return(2, nil)

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestCreatePremiumQuotaSuccess() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://original.com",
	}

	s.linkStorage.EXPECT().GetUserPlan(s.ctx, linkInfo.UserID).Return(&models.Plan{LinkLimit: 5}, nil)
	s.linkStorage.EXPECT().CountUserLinks(s.ctx, linkInfo.UserID).Return(4, nil)
	s.linkStorage.EXPECT().CreateLink(s.ctx, linkInfo).Return(nil)

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.NilError(s.T(), err)
}

func (s *LinkServiceCreateSuite) TestCreatePremiumQuotaExceeded() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://original.com",
	}

	s.linkStorage.EXPECT().GetUserPlan(s.ctx, linkInfo.UserID).Return(&models.Plan{LinkLimit: 5}, nil)
	s.linkStorage.EXPECT().CountUserLinks(s.ctx, linkInfo.UserID).Return(5, nil)

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestCreateGetUserPlanError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://original.com",
	}
	wantErr := errors.New("plan storage error")

	s.linkStorage.EXPECT().GetUserPlan(s.ctx, linkInfo.UserID).Return(nil, wantErr)

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *LinkServiceCreateSuite) TestCreateCountUserLinksError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "https://original.com",
	}
	wantErr := errors.New("link count storage error")

	s.linkStorage.EXPECT().GetUserPlan(s.ctx, linkInfo.UserID).Return(&models.Plan{LinkLimit: 2}, nil)
	s.linkStorage.EXPECT().CountUserLinks(s.ctx, linkInfo.UserID).Return(0, wantErr)

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *LinkServiceCreateSuite) TestCreateEmptyURLError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "",
	}

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestCreateLinkNilError() {
	err := s.linkService.CreateLink(s.ctx, nil)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestCreateZeroUserIDError() {
	linkInfo := &models.LinkInfo{
		UserID:      0,
		OriginalURL: "https://original.com",
	}

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestCreateLargerInt32UserIDError() {
	linkInfo := &models.LinkInfo{
		UserID:      math.MaxInt32 + 1,
		OriginalURL: "https://original.com",
	}

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestCreateInvalidURLError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "invalid-url",
	}

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestCreateInvalidSchemeURLError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "ftp://example.com",
	}

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestCreateEmptyHostURLError() {
	linkInfo := &models.LinkInfo{
		UserID:      1,
		OriginalURL: "http:/hostless",
	}

	err := s.linkService.CreateLink(s.ctx, linkInfo)

	assert.Check(s.T(), err != nil)
}

func TestExampleTestCreateSuite(t *testing.T) {
	suite.Run(t, new(LinkServiceCreateSuite))
}
