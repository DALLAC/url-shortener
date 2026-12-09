package bootstrap

import (
	"github.com/DALLAC/url-shortener/internal/services/linkService"
	click_event_processor "github.com/DALLAC/url-shortener/internal/services/processors/click_event_processor"
	link_event_processor "github.com/DALLAC/url-shortener/internal/services/processors/link_event_processor"
	"github.com/DALLAC/url-shortener/internal/services/redirectService"
)

func InitClickEventProcessor(linkService *linkService.LinkService) *click_event_processor.ClickEventProcessor {
	return click_event_processor.NewClickEventProcessor(linkService)
}

func InitLinkEventProcessor(redirectService *redirectService.RedirectService) *link_event_processor.LinkEventProcessor {
	return link_event_processor.NewLinkEventProcessor(redirectService)
}
