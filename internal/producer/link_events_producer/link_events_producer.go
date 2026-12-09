package link_events_producer

import (
	"github.com/segmentio/kafka-go"
)

type LinkEventsProducer struct {
	writer *kafka.Writer
}

func NewLinkEventsProducer(kafkaBroker []string, topicName string) *LinkEventsProducer {
	return &LinkEventsProducer{
		writer: &kafka.Writer{
			Addr:         kafka.TCP(kafkaBroker...),
			Topic:        topicName,
			Balancer:     &kafka.Hash{},
			RequiredAcks: kafka.RequireAll,
		},
	}
}
