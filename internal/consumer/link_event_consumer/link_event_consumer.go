package linkEventConsumer

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

type linkEventProcessor interface {
	Handle(ctx context.Context, event *models.LinkEvent) error
}

type LinkEventConsumer struct {
	linkEventProcessor linkEventProcessor
	kafkaBroker        []string
	topicName          string
}

func NewLinkEventConsumer(linkEventProcessor linkEventProcessor, kafkaBroker []string, topicName string) *LinkEventConsumer {
	return &LinkEventConsumer{
		linkEventProcessor: linkEventProcessor,
		kafkaBroker:        kafkaBroker,
		topicName:          topicName,
	}
}
