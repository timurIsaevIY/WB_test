package kafka

import (
	"WB_test/internal/models"
	"context"
)

type OrderHandler interface {
	CreateOrder(ctx context.Context, order models.Order) error
}
