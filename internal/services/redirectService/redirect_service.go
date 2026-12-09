package redirectService

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

type LinkClient interface {
	ResolveLink(ctx context.Context, shortCode string) (*models.LinkInfo, error)
}

type RedisStorage interface {
	AddLink(ctx context.Context, linkInfo *models.LinkInfo) error
	GetLinkByShortCode(ctx context.Context, shortCode string) (*models.LinkInfo, error)
	IncrementIP(ctx context.Context, ip string) (int64, error)
	DeleteLink(ctx context.Context, shortCode string) error
}

type ClickEventProducer interface {
	Produce(ctx context.Context, event *models.ClickEvent) error
}

type RedirectService struct {
	linkClient         LinkClient
	redisStorage       RedisStorage
	clickEventProducer ClickEventProducer
}

func NewRedirectService(ctx context.Context, linkClient LinkClient, redisStorage RedisStorage, clickEventProducer ClickEventProducer) *RedirectService {
	return &RedirectService{
		linkClient:         linkClient,
		redisStorage:       redisStorage,
		clickEventProducer: clickEventProducer,
	}
}
