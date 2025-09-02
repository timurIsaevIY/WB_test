package orders

import (
	"WB_test/internal/models"
	"context"
)

type OrderRepo interface {
	GetOrderByID(ctx context.Context, id string) (models.Order, error)
	GetLastOrderIDs(ctx context.Context, limit int) ([]string, error)
}
