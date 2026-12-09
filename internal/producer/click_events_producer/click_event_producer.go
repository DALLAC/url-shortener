package click_events_producer

import (
	"github.com/segmentio/kafka-go"
)

type ClickEventsProducer struct {
	writer *kafka.Writer
}

func NewClickEventsProducer(kafkaBroker []string, topicName string) *ClickEventsProducer {
	return &ClickEventsProducer{
		writer: &kafka.Writer{
			Addr:     kafka.TCP(kafkaBroker...),
			Topic:    topicName,
			Balancer: &kafka.Hash{},
		},
	}
}
