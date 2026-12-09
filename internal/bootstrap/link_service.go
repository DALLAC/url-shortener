package bootstrap

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/producer/link_events_producer"
	"github.com/DALLAC/url-shortener/internal/services/linkService"
	"github.com/DALLAC/url-shortener/internal/storage/pgstorage"
)

func InitLinkService(storage *pgstorage.PGstorage, linkEventProducer *link_events_producer.LinkEventsProducer) *linkService.LinkService {
	return linkService.NewLinkService(context.Background(), storage, linkEventProducer)
}
