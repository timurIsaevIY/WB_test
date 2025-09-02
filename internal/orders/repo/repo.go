package repo

import (
	"WB_test/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type OrderRepoImpl struct {
	db *sql.DB
}

func NewOrderImpl(db *sql.DB) *OrderRepoImpl {
	return &OrderRepoImpl{db}
}

func (o *OrderRepoImpl) GetOrderByID(ctx context.Context, id string) (models.Order, error) {
	query := `
SELECT 
  o.order_uid, o.track_number, o.entry, o.locale, o.internal_signature,
  o.customer_id, o.delivery_service, o.shardkey, o.sm_id, o.date_created, o.oof_shard,
  d.name, d.phone, d.zip, d.city, d.address, d.region, d.email,
  p."transaction", p.request_id, p.currency, p.provider, p.amount, p.payment_dt,
  p.bank, p.delivery_cost, p.goods_total, p.custom_fee
FROM orders o
JOIN deliveries d ON o.order_uid = d.order_uid 
JOIN payments p ON o.order_uid = p.order_uid 
WHERE o.order_uid=$1`
	row := o.db.QueryRowContext(ctx, query, id)
	var order models.Order
	err := row.Scan(
		&order.OrderUID,
		&order.TrackNumber,
		&order.Entry,
		&order.Locale,
		&order.InternalSignature,
		&order.CustomerID,
		&order.DeliveryService,
		&order.ShardKey,
		&order.SmID,
		&order.DateCreated,
		&order.OofShard,

		&order.Delivery.Name,
		&order.Delivery.Phone,
		&order.Delivery.Zip,
		&order.Delivery.City,
		&order.Delivery.Address,
		&order.Delivery.Region,
		&order.Delivery.Email,

		&order.Payment.Transaction,
		&order.Payment.RequestID,
		&order.Payment.Currency,
		&order.Payment.Provider,
		&order.Payment.Amount,
		&order.Payment.PaymentDT,
		&order.Payment.Bank,
		&order.Payment.DeliveryCost,
		&order.Payment.GoodsTotal,
		&order.Payment.CustomFee,
	)
	if err != nil {
		return order, fmt.Errorf("Failed get order: %w", err)
	}
	query = `SELECT 
    			chrt_id, track_number, price, rid, name, sale, "size",
            	total_price, nm_id, brand, status
			FROM items i
			WHERE i.order_uid=$1`
	var items []models.Item
	rows, err := o.db.QueryContext(ctx, query, id)
	if err != nil {
		return order, fmt.Errorf("Failed get items: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var item models.Item
		err := rows.Scan(
			&item.ChrtID,
			&item.TrackNumber,
			&item.Price,
			&item.Rid,
			&item.Name,
			&item.Sale,
			&item.Size,
			&item.TotalPrice,
			&item.NmID,
			&item.Brand,
			&item.Status,
		)
		if err != nil {
			return models.Order{}, fmt.Errorf("Failed scan item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return models.Order{}, fmt.Errorf("Failed get items: %w", err)
	}
	order.Items = items
	return order, nil
}

func (o *OrderRepoImpl) GetLastOrderIDs(ctx context.Context, limit int) ([]string, error) {
	query := `SELECT order_uid FROM orders ORDER BY date_created DESC LIMIT $1`
	rows, err := o.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch recent order IDs: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("failed to scan order_id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row error: %w", err)
	}
	return ids, nil
}
