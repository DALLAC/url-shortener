package clickEventConsumer

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/DALLAC/url-shortener/internal/models"
	"github.com/segmentio/kafka-go"
)

func (c *ClickEventConsumer) Consume(ctx context.Context) {
	r := kafka.NewReader(kafka.ReaderConfig{
		Brokers:           c.kafkaBroker,
		GroupID:           "ClickEventConsumer_group",
		Topic:             c.topicName,
		HeartbeatInterval: 3 * time.Second,
		SessionTimeout:    30 * time.Second,
	})
	defer r.Close()

	for {
		msg, err := r.FetchMessage(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			slog.Error("ClickInfoConsumer.consume error", "error", err.Error())
			continue
		}

		var clickInfo models.ClickEvent
		err = json.Unmarshal(msg.Value, &clickInfo)
		if err != nil {
			slog.Error("parce", "error", err)
		} else {
			err = c.clickEventProcessor.Handle(ctx, &clickInfo)
			if err != nil {
				slog.Error("Handle", "error", err)
				return
			}
		}

		err = r.CommitMessages(ctx, msg)
		if err != nil {
			slog.Error("CommitMessages", "error", err)
			return
		}
	}
}
