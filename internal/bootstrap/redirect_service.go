package bootstrap

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/clients/link_client"
	"github.com/DALLAC/url-shortener/internal/producer/click_events_producer"
	"github.com/DALLAC/url-shortener/internal/services/redirectService"
	"github.com/DALLAC/url-shortener/internal/storage/redisstorage"
)

func InitRedirectService(client *link_client.LinkClient, storage *redisstorage.RedisStorage, producer *click_events_producer.ClickEventsProducer) *redirectService.RedirectService {
	return redirectService.NewRedirectService(context.Background(), client, storage, producer)
}
