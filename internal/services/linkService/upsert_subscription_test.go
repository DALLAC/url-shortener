package linkService

import (
	"errors"
	"math"

	"github.com/DALLAC/url-shortener/internal/models"
	"gotest.tools/v3/assert"
)

func (s *LinkServiceCreateSuite) TestUpsertSubscriptionSuccess() {
	subscription := &models.Subscription{
		UserID: 1,
		PlanID: 2,
	}

	s.linkStorage.EXPECT().UpsertSubscription(s.ctx, subscription).Return(nil)

	err := s.linkService.UpsertSubscription(s.ctx, subscription)

	assert.NilError(s.T(), err)
}

func (s *LinkServiceCreateSuite) TestUpsertSubscriptionStorageError() {
	subscription := &models.Subscription{
		UserID: 1,
		PlanID: 2,
	}
	wantErr := errors.New("error")

	s.linkStorage.EXPECT().UpsertSubscription(s.ctx, subscription).Return(wantErr)

	err := s.linkService.UpsertSubscription(s.ctx, subscription)

	assert.ErrorIs(s.T(), err, wantErr)
}

func (s *LinkServiceCreateSuite) TestUpsertSubscriptionNilError() {
	err := s.linkService.UpsertSubscription(s.ctx, nil)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestUpsertSubscriptionZeroUserIDError() {
	subscription := &models.Subscription{
		UserID: 0,
		PlanID: 2,
	}

	err := s.linkService.UpsertSubscription(s.ctx, subscription)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestUpsertSubscriptionInvalidUserIDError() {
	subscription := &models.Subscription{
		UserID: math.MaxInt32 + 1,
		PlanID: 2,
	}

	err := s.linkService.UpsertSubscription(s.ctx, subscription)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestUpsertSubscriptionZeroPlanIDError() {
	subscription := &models.Subscription{
		UserID: 1,
		PlanID: 0,
	}

	err := s.linkService.UpsertSubscription(s.ctx, subscription)

	assert.Check(s.T(), err != nil)
}

func (s *LinkServiceCreateSuite) TestUpsertSubscriptionInvalidPlanIDError() {
	subscription := &models.Subscription{
		UserID: 1,
		PlanID: math.MaxInt32 + 1,
	}

	err := s.linkService.UpsertSubscription(s.ctx, subscription)

	assert.Check(s.T(), err != nil)
}
