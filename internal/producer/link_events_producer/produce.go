package link_events_producer

import (
	"context"
	"encoding/json"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/pkg/errors"
	"github.com/segmentio/kafka-go"
)

func (p *LinkEventsProducer) Produce(ctx context.Context, event *models.LinkEvent) error {
	value, err := json.Marshal(event)
	if err != nil {
		return errors.Wrap(err, "Failed to marshal link event")
	}

	m := kafka.Message{
		Key:   []byte(event.ShortCode),
		Value: value,
	}

	if err := p.writer.WriteMessages(ctx, m); err != nil {
		return errors.Wrap(err, "Failed to write message")
	}

	return nil
}
