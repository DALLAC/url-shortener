package bootstrap

import (
	"fmt"

	"github.com/DALLAC/url-shortener/config"
	"github.com/DALLAC/url-shortener/internal/producer/click_events_producer"
	"github.com/DALLAC/url-shortener/internal/producer/link_events_producer"
)

func InitClickEventsProducer(cfg *config.Config) *click_events_producer.ClickEventsProducer {
	kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return click_events_producer.NewClickEventsProducer(kafkaBrokers, cfg.Kafka.ClickEventsTopicName)
}

func InitLinkEventsProducer(cfg *config.Config) *link_events_producer.LinkEventsProducer {
	kafkaBrokers := []string{fmt.Sprintf("%v:%v", cfg.Kafka.Host, cfg.Kafka.Port)}
	return link_events_producer.NewLinkEventsProducer(kafkaBrokers, cfg.Kafka.LinkEventsTopicName)
}
