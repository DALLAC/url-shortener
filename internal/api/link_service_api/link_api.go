package link_service_api

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/DALLAC/url-shortener/internal/pb/link_api"
)

type LinkService interface {
	GetLinkByShortCode(ctx context.Context, shortCode string) (*models.LinkInfo, error)
	CreateLink(ctx context.Context, linkInfo *models.LinkInfo) error
	UpsertSubscription(ctx context.Context, subscription *models.Subscription) error
	UpdateLink(ctx context.Context, linkInfo *models.LinkInfo) error
	DisableLink(ctx context.Context, linkInfo *models.LinkInfo) error
}

// LinkServiceAPI реализует grpc LinksServiceServer
type LinkServiceAPI struct {
	link_api.UnimplementedLinkServiceServer
	linkService LinkService
}

func NewLinkServiceAPI(linkService LinkService) *LinkServiceAPI {
	return &LinkServiceAPI{
		linkService: linkService,
	}
}
