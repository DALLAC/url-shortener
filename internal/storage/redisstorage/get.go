package redisstorage

import (
	"context"
	"encoding/json"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/pkg/errors"
)

func (storage *RedisStorage) GetLinkByShortCode(ctx context.Context, shortCode string) (*models.LinkInfo, error) {
	key := "link:" + shortCode

	urlInfo, err := storage.db.Get(ctx, key).Bytes()
	if err != nil {
		return nil, errors.Wrap(err, "Failed to get link from cache")
	}

	linkInfo := &models.LinkInfo{}
	err = json.Unmarshal(urlInfo, linkInfo)
	if err != nil {
		return nil, errors.Wrap(err, "Failed to unmarshal link info")
	}

	return linkInfo, nil
}
