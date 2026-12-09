package main

import (
	"fmt"
	"os"

	"github.com/DALLAC/url-shortener/config"
	"github.com/DALLAC/url-shortener/internal/bootstrap"
)

func main() {

	cfg, err := config.LoadConfig(os.Getenv("configPath"))
	if err != nil {
		panic(fmt.Sprintf("ошибка парсинга конфига, %v", err))
	}
	client := bootstrap.InitLinkClient(cfg)
	storage := bootstrap.InitRedisStorage(cfg)
	producer := bootstrap.InitClickEventsProducer(cfg)
	redirectService := bootstrap.InitRedirectService(client, storage, producer)
	linkEventProcessor := bootstrap.InitLinkEventProcessor(redirectService)
	linkEventConsumer := bootstrap.InitLinkEventConsumer(cfg, linkEventProcessor)
	redirectAPI := bootstrap.InitRedirectServiceAPI(redirectService)
	bootstrap.RedirectAppRun(*redirectAPI, linkEventConsumer)
}
