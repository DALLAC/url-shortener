package clickEventConsumer

import (
	"context"

	"github.com/DALLAC/url-shortener/internal/models"
)

type clickEventProcessor interface {
	Handle(ctx context.Context, event *models.ClickEvent) error
}

type ClickEventConsumer struct {
	clickEventProcessor clickEventProcessor
	kafkaBroker         []string
	topicName           string
}

func NewClickEventConsumer(clickEventProcessor clickEventProcessor, kafkaBroker []string, topicName string) *ClickEventConsumer {
	return &ClickEventConsumer{
		clickEventProcessor: clickEventProcessor,
		kafkaBroker:         kafkaBroker,
		topicName:           topicName,
	}
}
