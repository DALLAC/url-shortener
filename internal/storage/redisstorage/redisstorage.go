package redisstorage

import (
	"context"

	"github.com/pkg/errors"
	"github.com/redis/go-redis/v9"
)

type RedisStorage struct {
	db *redis.Client
}

func NewRedisStorage(connString string) (*RedisStorage, error) {
	cfg, err := redis.ParseURL(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	client := redis.NewClient(cfg)
	if err := client.Ping(context.Background()).Err(); err != nil {
		_ = client.Close()
		return nil, errors.Wrap(err, "ошибка подключения")
	}

	return &RedisStorage{db: client}, nil
}
