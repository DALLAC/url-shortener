package click_events_producer

import (
	"context"
	"encoding/json"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

func (p *ClickEventsProducer) Produce(ctx context.Context, event *models.ClickEvent) error {
	value, err := json.Marshal(event)
	if err != nil {
		return errors.Wrap(err, "Failed to marshal click event")
	}

	m := kafka.Message{
		Value: value,
	}

	if err := p.writer.WriteMessages(ctx, m); err != nil {
		return errors.Wrap(err, "Failed to write message")
	}

	return nil
}
