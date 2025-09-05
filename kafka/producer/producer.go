package producer

import (
	"WB_test/internal/config"
	"WB_test/internal/models"
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/segmentio/kafka-go"
)

func StartKafkaWriter(ctx context.Context, cfg config.Config) {
	writer := kafka.Writer{
		Addr:     kafka.TCP(cfg.Kafka.Address),
		Balancer: &kafka.LeastBytes{},
		Topic:    cfg.Kafka.Topic,
	}
	defer writer.Close()

	for i := 0; i < 1000000; i++ {
		order := GenerateOrder()

		if err := order.Validate(); err != nil {
			log.Printf("Validation error: %v", err)
			continue
		}

		data, err := json.Marshal(order)
		if err != nil {
			log.Printf("Marshal error: %v", err)
			continue
		}

		err = writer.WriteMessages(ctx, kafka.Message{
			Key:   []byte(order.OrderUID),
			Value: data,
		})
		if err != nil {
			log.Printf("Kafka write error: %v", err)
		} else {
			log.Printf("Order sent: %s", order.OrderUID)
		}

		time.Sleep(10 * time.Millisecond)
	}
}

func GenerateOrder() models.Order {
	now := time.Now()
	orderUID := uuid.NewString()

	return models.Order{
		OrderUID:          orderUID,
		TrackNumber:       "TRK" + RandString(6),
		Entry:             "WB",
		Locale:            "en",
		InternalSignature: "",
		CustomerID:        "cust_" + RandString(4),
		DeliveryService:   "dhl",
		ShardKey:          "9",
		SmID:              rand.Intn(100),
		DateCreated:       now,
		OofShard:          "1",

		Delivery: models.Delivery{
			Name:    "John Doe",
			Phone:   "+123456789",
			Zip:     "123456",
			City:    "City",
			Address: "Some street",
			Region:  "Some region",
			Email:   "john@example.com",
		},

		Payment: models.Payment{
			Transaction:  uuid.NewString(),
			RequestID:    "",
			Currency:     "USD",
			Provider:     "stripe",
			Amount:       1000,
			PaymentDT:    now.Unix(),
			Bank:         "bankX",
			DeliveryCost: 100,
			GoodsTotal:   900,
			CustomFee:    0,
		},

		Items: []models.Item{
			{
				ChrtID:      int64(rand.Intn(100000)),
				TrackNumber: "TRK" + RandString(6),
				Price:       450,
				Rid:         uuid.NewString(),
				Name:        "T-shirt",
				Sale:        10,
				Size:        "M",
				TotalPrice:  405,
				NmID:        int64(rand.Intn(100000)),
				Brand:       "BrandX",
				Status:      202,
			},
		},
	}
}

func RandString(n int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	s := make([]rune, n)
	for i := range s {
		s[i] = letters[rand.Intn(len(letters))]
	}
	return string(s)
}
