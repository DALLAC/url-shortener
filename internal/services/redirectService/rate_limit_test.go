package redirectService

import (
	"context"
	"errors"
	"testing"

	"github.com/DALLAC/url-shortener/internal/services/redirectService/mocks"
	"github.com/stretchr/testify/suite"
	"gotest.tools/v3/assert"
)

type RedirectServiceRedisSuite struct {
	suite.Suite
	ctx                context.Context
	linkClient         *mocks.LinkClient
	redirectService    *RedirectService
	redisStorage       *mocks.RedisStorage
	clickEventProducer *mocks.ClickEventProducer
}

func (s *RedirectServiceRedisSuite) SetupTest() {
	s.linkClient = mocks.NewLinkClient(s.T())
	s.ctx = context.Background()
	s.redisStorage = mocks.NewRedisStorage(s.T())
	s.redirectService = NewRedirectService(s.ctx, s.linkClient, s.redisStorage, s.clickEventProducer)
}

func (s *RedirectServiceRedisSuite) TestCheckRateLimitSuccess() {
	ip := "127.0.0.1"

	s.redisStorage.EXPECT().IncrementIP(s.ctx, ip).Return(4, nil)

	got, err := s.redirectService.CheckRateLimit(s.ctx, ip)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), got == true)
}

func (s *RedirectServiceRedisSuite) TestCheckRateLimitFailed() {
	ip := "127.0.0.1"

	s.redisStorage.EXPECT().IncrementIP(s.ctx, ip).Return(11, nil)

	got, err := s.redirectService.CheckRateLimit(s.ctx, ip)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), got == false)
}

func (s *RedirectServiceRedisSuite) TestCheckRateLimitUpperBoundSuccess() {
	ip := "127.0.0.1"

	s.redisStorage.EXPECT().IncrementIP(s.ctx, ip).Return(10, nil)

	got, err := s.redirectService.CheckRateLimit(s.ctx, ip)

	assert.NilError(s.T(), err)
	assert.Check(s.T(), got == true)
}

func (s *RedirectServiceRedisSuite) TestCheckRateLimitRedisError() {
	ip := "127.0.0.1"
	wantErr := errors.New("error")

	s.redisStorage.EXPECT().IncrementIP(s.ctx, ip).Return(0, wantErr)

	got, err := s.redirectService.CheckRateLimit(s.ctx, ip)

	assert.ErrorIs(s.T(), err, wantErr)
	assert.Check(s.T(), got == false)
}

func TestExampleTestRediSuite(t *testing.T) {
	suite.Run(t, new(RedirectServiceRedisSuite))
}
