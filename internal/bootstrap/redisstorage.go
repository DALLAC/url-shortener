package bootstrap

import (
	"fmt"
	"log"

	"github.com/DALLAC/url-shortener/config"
	"github.com/DALLAC/url-shortener/internal/storage/redisstorage"
)

func InitRedisStorage(cfg *config.Config) *redisstorage.RedisStorage {

	connectionString := fmt.Sprintf("redis://%s:%d",
		cfg.Redis.Host, cfg.Redis.Port)
	storage, err := redisstorage.NewRedisStorage(connectionString)
	if err != nil {
		log.Panicf("ошибка инициализации редис, %v", err)
		panic(err)
	}
	return storage
}
