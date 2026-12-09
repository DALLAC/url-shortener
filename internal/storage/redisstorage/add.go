package redisstorage

import (
	"context"
	"encoding/json"
	"time"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/pkg/errors"
)

func (storage *RedisStorage) AddLink(ctx context.Context, linkInfo *models.LinkInfo) error {
	value, err := json.Marshal(linkInfo)
	if err != nil {
		return errors.Wrap(err, "marshal link info")
	}

	key := "link:" + linkInfo.ShortCode
	ttl := 5 * time.Minute
	return storage.db.Set(ctx, key, value, ttl).Err()
}
