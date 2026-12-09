package linkService

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

type LinkStorage interface {
	GetLinkByShortCode(ctx context.Context, shortCode string) (*models.LinkInfo, error)
	CreateLink(ctx context.Context, link *models.LinkInfo) error
	UpdateClickStats(ctx context.Context, event *models.ClickEvent) error
	GetUserPlan(ctx context.Context, userID uint64) (*models.Plan, error)
	CountUserLinks(ctx context.Context, userID uint64) (int64, error)
	UpsertSubscription(ctx context.Context, subscription *models.Subscription) error
	UpdateLink(ctx context.Context, linkInfo *models.LinkInfo) error
	DisableLink(ctx context.Context, linkInfo *models.LinkInfo) error
}

type LinkEventProducer interface {
	Produce(ctx context.Context, event *models.LinkEvent) error
}

type LinkService struct {
	linkStorage       LinkStorage
	linkEventProducer LinkEventProducer
}

func NewLinkService(ctx context.Context, linkStorage LinkStorage, linkEventProducer LinkEventProducer) *LinkService {
	return &LinkService{
		linkStorage:       linkStorage,
		linkEventProducer: linkEventProducer,
	}
}
