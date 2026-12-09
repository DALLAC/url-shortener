package bootstrap

import (
	"fmt"
	"log"

	"github.com/DALLAC/url-shortener/config"
	"github.com/DALLAC/url-shortener/internal/storage/pgstorage"
)

func InitPGStorage(cfg *config.Config) *pgstorage.PGstorage {

	connectionString := fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		cfg.Reddis.Username, cfg.Reddis.Password, cfg.Reddis.Host, cfg.Reddis.Port, cfg.Reddis.DBName, cfg.Reddis.SSLMode)
	storage, err := pgstorage.NewPGStorge(connectionString)
	if err != nil {
		log.Panicf("ошибка инициализации БД, %v", err)
		panic(err)
	}
	return storage
}
