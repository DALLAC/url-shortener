package bootstrap

import (
	"fmt"
	"log"

	"github.com/DALLAC/url-shortener/config"
	"github.com/DALLAC/url-shortener/internal/clients/link_client"
)

func InitLinkClient(cfg *config.Config) *link_client.LinkClient {
	addr := fmt.Sprintf("%s:%d", cfg.LinkServiceSettings.Host, cfg.LinkServiceSettings.Port)
	client, err := link_client.NewLinkClient(addr)

	if err != nil {
		log.Panicf("ошибка инициализации gRPC-клиента link-service, %v", err)
	}

	return client
}
