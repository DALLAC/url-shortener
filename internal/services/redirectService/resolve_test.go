package redirectService

import (
	"context"
	"errors"
	"testing"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/services/redirectService/mocks"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type RedirectServiceRedirectSuite struct {
	suite.Suite
	ctx                context.Context
	linkClient         *mocks.LinkClient
	redirectService    *RedirectService
	redisStorage       *mocks.RedisStorage
	clickEventProducer *mocks.ClickEventProducer
}

func (s *RedirectServiceRedirectSuite) SetupTest() {
	s.linkClient = mocks.NewLinkClient(s.T())
	s.ctx = context.Background()
	s.redisStorage = mocks.NewRedisStorage(s.T())
	s.clickEventProducer = mocks.NewClickEventProducer(s.T())
	s.redirectService = NewRedirectService(s.ctx, s.linkClient, s.redisStorage, s.clickEventProducer)
}

func (s *RedirectServiceRedirectSuite) TestResolveSuccess() {
	linkInfo := &models.LinkInfo{
		ShortCode: "abc123",
		IsActive:  true,
	}

	s.redisStorage.EXPECT().GetLinkByShortCode(s.ctx, linkInfo.ShortCode).Return(nil, redis.Nil)
	s.linkClient.EXPECT().ResolveLink(s.ctx, linkInfo.ShortCode).Return(linkInfo, nil)
	s.redisStorage.EXPECT().AddLink(s.ctx, linkInfo).Return(nil)

	s.clickEventProducer.EXPECT().Produce(s.ctx, mock.Anything).Return(nil).Once()
	got, err := s.redirectService.ResolveLink(s.ctx, linkInfo.ShortCode)
	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, linkInfo)
}

func (s *RedirectServiceRedirectSuite) TestResolveNotFoundError() {
	s.redisStorage.EXPECT().GetLinkByShortCode(s.ctx, "abc123").Return(nil, redis.Nil)
	s.linkClient.EXPECT().ResolveLink(s.ctx, "abc123").Return(nil, nil)

	got, err := s.redirectService.ResolveLink(s.ctx, "abc123")
	assert.Check(s.T(), err != nil)
	assert.Check(s.T(), got == nil)
}

func (s *RedirectServiceRedirectSuite) TestResolveNotActiveError() {
	linkInfo := &models.LinkInfo{
		ShortCode: "abc123",
		IsActive:  false,
	}

	s.redisStorage.EXPECT().GetLinkByShortCode(s.ctx, linkInfo.ShortCode).Return(nil, redis.Nil)
	s.linkClient.EXPECT().ResolveLink(s.ctx, linkInfo.ShortCode).Return(linkInfo, nil)
	got, err := s.redirectService.ResolveLink(s.ctx, linkInfo.ShortCode)
	assert.Check(s.T(), err != nil)
	assert.Check(s.T(), got == nil)
}

func (s *RedirectServiceRedirectSuite) TestResolveGotError() {
	wantErr := errors.New("Error")
	s.redisStorage.EXPECT().GetLinkByShortCode(s.ctx, "abc123").Return(nil, redis.Nil)
	s.linkClient.EXPECT().ResolveLink(s.ctx, "abc123").Return(nil, wantErr)
	got, err := s.redirectService.ResolveLink(s.ctx, "abc123")
	assert.ErrorIs(s.T(), err, wantErr)
	assert.Check(s.T(), got == nil)
}

func (s *RedirectServiceRedirectSuite) TestResolveRedisCacheSuccess() {
	linkInfo := &models.LinkInfo{
		ShortCode: "abc123",
		IsActive:  true,
	}
	s.redisStorage.EXPECT().GetLinkByShortCode(s.ctx, linkInfo.ShortCode).Return(linkInfo, nil)
	s.clickEventProducer.EXPECT().Produce(s.ctx, mock.Anything).Return(nil).Once()
	got, err := s.redirectService.ResolveLink(s.ctx, linkInfo.ShortCode)
	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, linkInfo)
}

func (s *RedirectServiceRedirectSuite) TestResolveRedisCacheError() {
	linkInfo := &models.LinkInfo{
		ShortCode: "abc123",
		IsActive:  true,
	}

	s.redisStorage.EXPECT().GetLinkByShortCode(s.ctx, linkInfo.ShortCode).Return(nil, errors.New("Redis error"))
	s.linkClient.EXPECT().ResolveLink(s.ctx, linkInfo.ShortCode).Return(linkInfo, nil)
	s.redisStorage.EXPECT().AddLink(s.ctx, linkInfo).Return(nil)

	s.clickEventProducer.EXPECT().Produce(s.ctx, mock.Anything).Return(nil).Once()
	got, err := s.redirectService.ResolveLink(s.ctx, linkInfo.ShortCode)
	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, linkInfo)
}

func (s *RedirectServiceRedirectSuite) TestResolveRedisCacheWriteError() {
	linkInfo := &models.LinkInfo{
		ShortCode: "abc123",
		IsActive:  true,
	}
	s.redisStorage.EXPECT().GetLinkByShortCode(s.ctx, linkInfo.ShortCode).Return(nil, redis.Nil)
	s.linkClient.EXPECT().ResolveLink(s.ctx, linkInfo.ShortCode).Return(linkInfo, nil)
	s.redisStorage.EXPECT().AddLink(s.ctx, linkInfo).Return(errors.New("Redis write error"))
	s.clickEventProducer.EXPECT().Produce(s.ctx, mock.Anything).Return(nil).Once()
	got, err := s.redirectService.ResolveLink(s.ctx, linkInfo.ShortCode)
	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, linkInfo)
}

func (s *RedirectServiceRedirectSuite) TestResolveClickProduceError() {
	linkInfo := &models.LinkInfo{
		ShortCode: "abc123",
		IsActive:  true,
	}

	s.redisStorage.EXPECT().GetLinkByShortCode(s.ctx, linkInfo.ShortCode).Return(linkInfo, nil)
	s.clickEventProducer.EXPECT().Produce(s.ctx, mock.Anything).Return(errors.New("Kafka error")).Once()

	got, err := s.redirectService.ResolveLink(s.ctx, linkInfo.ShortCode)
	assert.NilError(s.T(), err)
	assert.DeepEqual(s.T(), got, linkInfo)
}

func TestExampleTestRedirectSuite(t *testing.T) {
	suite.Run(t, new(RedirectServiceRedirectSuite))
}
