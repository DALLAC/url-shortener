package bootstrap

import (
	server "github.com/DALLAC/url-shortener/internal/api/redirect_service_api"
	"github.com/DALLAC/url-shortener/internal/services/redirectService"
)

func InitRedirectServiceAPI(redirectService *redirectService.RedirectService) *server.RedirectServiceAPI {
	return server.NewRedirectServiceAPI(redirectService)
}
