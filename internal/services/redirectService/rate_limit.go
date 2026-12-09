package redirectService

import (
	"context"
)

func (s *RedirectService) CheckRateLimit(ctx context.Context, ip string) (bool, error) {
	rateLimit := int64(10)

	count, err := s.redisStorage.IncrementIP(ctx, ip)
	if err != nil {
		return false, err
	}

	return count <= rateLimit, nil
}
