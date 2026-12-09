package bootstrap

import (
	server "github.com/DALLAC/url-shortener/internal/api/link_service_api"
	"github.com/DALLAC/url-shortener/internal/services/linkService"
)

func InitLinkServiceAPI(linkService *linkService.LinkService) *server.LinkServiceAPI {
	return server.NewLinkServiceAPI(linkService)
}
