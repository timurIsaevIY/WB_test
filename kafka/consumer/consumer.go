package consumer

import (
	"WB_test/internal/config"
	"WB_test/internal/models"
	i "WB_test/kafka"
	"context"
	"encoding/json"
	"github.com/segmentio/kafka-go"
	"log/slog"
)

func StartKafkaReader(handler i.OrderHandler, logger *slog.Logger, ctx context.Context, cfg config.Config) {
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        []string{cfg.Kafka.Address},
		Topic:          cfg.Kafka.Topic,
		CommitInterval: 0,
		GroupID:        "group",
		StartOffset:    kafka.FirstOffset,
	})
	defer reader.Close()

	for {
		select {
		case <-ctx.Done():
			logger.Info("Exiting KafkaReader")
			return
		default:
		}
		msg, err := reader.FetchMessage(ctx)
		if err != nil {
			logger.Error("Fetch error: %v", err)
			continue
		}

		var order models.Order
		if err = json.Unmarshal(msg.Value, &order); err != nil {
			logger.Error("Unmarshal error:", "error", err, "msg", string(msg.Value))
			continue
		}
		logger.Info("Order received", "order_uid", order.OrderUID)
		if err = order.Validate(); err != nil {
			logger.Error("Validate error:", "error", err, "order_uid", order.OrderUID)
			continue
		}
		if err = handler.CreateOrder(ctx, order); err != nil {
			logger.Error("Handler error:", "error", err, "order_uid", order.OrderUID)
			continue
		}

		logger.Info("Order created", "order_uid", order.OrderUID)

		if err := reader.CommitMessages(ctx, msg); err != nil {
			logger.Error("Commit error:", "error", err, "msg", order)
		}
	}
}
