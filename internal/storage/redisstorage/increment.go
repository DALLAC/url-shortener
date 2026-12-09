package redisstorage

import (
	"context"
	"fmt"
	"time"

	"github.com/pkg/errors"
)

func (storage *RedisStorage) IncrementIP(ctx context.Context, ip string) (int64, error) {
	key := fmt.Sprintf("ip:%s", ip)

	pipeline := storage.db.TxPipeline()
	incr := pipeline.Incr(ctx, key)
	pipeline.ExpireNX(ctx, key, time.Minute)

	_, err := pipeline.Exec(ctx)
	if err != nil {
		return 0, errors.Wrap(err, "failed to increment and set TTL")
	}

	return incr.Val(), nil
}
