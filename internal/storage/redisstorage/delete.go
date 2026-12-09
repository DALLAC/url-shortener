package redisstorage

import (
	"context"
)

func (storage *RedisStorage) DeleteLink(ctx context.Context, shortCode string) error {
	key := "link:" + shortCode

	return storage.db.Del(ctx, key).Err()
}
