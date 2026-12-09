package bootstrap

import (
	"fmt"

	"github.com/DALLAC/url-shortener/config"
	click_event_consumer "github.com/DALLAC/url-shortener/internal/consumer/click_event_consumer"
	link_event_consumer "github.com/DALLAC/url-shortener/internal/consumer/link_event_consumer"
	click_event_processor "github.com/DALLAC/url-shortener/internal/services/processors/click_event_processor"
	link_event_processor "github.com/DALLAC/url-shortener/internal/services/processors/link_event_processor"
)

func InitClickEventConsumer(cfg *config.Config, clickEventProcessor *click_event_processor.ClickEventProcessor) *click_event_consumer.ClickEventConsumer {
	kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return click_event_consumer.NewClickEventConsumer(clickEventProcessor, kafkaBrokers, cfg.Kafka.ClickEventsTopicName)
}

func InitLinkEventConsumer(cfg *config.Config, linkEventProcessor *link_event_processor.LinkEventProcessor) *link_event_consumer.LinkEventConsumer {
	kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return link_event_consumer.NewLinkEventConsumer(linkEventProcessor, kafkaBrokers, cfg.Kafka.LinkEventsTopicName)
}
