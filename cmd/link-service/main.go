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
	storage := bootstrap.InitPGStorage(cfg)
	producer := bootstrap.InitLinkEventsProducer(cfg)
	linkService := bootstrap.InitLinkService(storage, producer)
	clickEventProcessor := bootstrap.InitClickEventProcessor(linkService)
	clickEventConsumer := bootstrap.InitClickEventConsumer(cfg, clickEventProcessor)
	linkAPI := bootstrap.InitLinkServiceAPI(linkService)
	bootstrap.AppRun(*linkAPI, clickEventConsumer)
}
