package handler

import (
	"WB_test/internal/models"
	"context"
	"database/sql"
	"fmt"
)

type OrderHandlerImpl struct {
	db *sql.DB
}

func NewOrderHandler(db *sql.DB) *OrderHandlerImpl {
	return &OrderHandlerImpl{db: db}
}

func (h *OrderHandlerImpl) CreateOrder(ctx context.Context, order models.Order) error {
	query := `
INSERT INTO orders
(order_uid, track_number, entry, locale, internal_signature, customer_id, delivery_service, shardkey, sm_id, date_created, oof_shard, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, NOW(), NOW())
ON CONFLICT (order_uid) DO UPDATE
SET track_number       = EXCLUDED.track_number,
    entry              = EXCLUDED.entry,
    locale             = EXCLUDED.locale,
    internal_signature = EXCLUDED.internal_signature,
    customer_id        = EXCLUDED.customer_id,
    delivery_service   = EXCLUDED.delivery_service,
    shardkey           = EXCLUDED.shardkey,
    sm_id              = EXCLUDED.sm_id,
    date_created       = EXCLUDED.date_created,
    oof_shard          = EXCLUDED.oof_shard,
    updated_at         = NOW();
`
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("error begining trandaction: %w", err)
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, query,
		order.OrderUID,
		order.TrackNumber,
		order.Entry,
		order.Locale,
		order.InternalSignature,
		order.CustomerID,
		order.DeliveryService,
		order.ShardKey,
		order.SmID,
		order.DateCreated,
		order.OofShard,
	)
	if err != nil {
		return fmt.Errorf("error creating order: %w", err)
	}
	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("error creating order: no rows affected")
	}
	query = `
INSERT INTO deliveries 
    (order_uid, name, phone, zip, city, address, region, email)
VALUES 
    ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (order_uid) DO UPDATE
SET
    "name"    = EXCLUDED."name",
    phone   = EXCLUDED.phone,
    zip     = EXCLUDED.zip,
    city    = EXCLUDED.city,
    address = EXCLUDED.address,
    region  = EXCLUDED.region,
    email   = EXCLUDED.email;
`
	res, err = tx.ExecContext(ctx, query,
		order.OrderUID,
		order.Delivery.Name,
		order.Delivery.Phone,
		order.Delivery.Zip,
		order.Delivery.City,
		order.Delivery.Address,
		order.Delivery.Region,
		order.Delivery.Email,
	)
	if err != nil {
		return fmt.Errorf("error creating deliveries: %w", err)
	}
	rowsAffected, err = res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting delivery rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("error creating deliveries: no rows affected")
	}

	query = `
INSERT INTO payments (
    order_uid, "transaction", request_id, currency, provider,
    amount, payment_dt, bank, delivery_cost, goods_total, custom_fee
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10, $11
)
ON CONFLICT (order_uid) DO UPDATE
SET
    "transaction"  = EXCLUDED."transaction",
    request_id     = EXCLUDED.request_id,
    currency       = EXCLUDED.currency,
    provider       = EXCLUDED.provider,
    amount         = EXCLUDED.amount,
    payment_dt     = EXCLUDED.payment_dt,
    bank           = EXCLUDED.bank,
    delivery_cost  = EXCLUDED.delivery_cost,
    goods_total    = EXCLUDED.goods_total,
    custom_fee     = EXCLUDED.custom_fee;
`
	res, err = tx.ExecContext(ctx, query,
		order.OrderUID,
		order.Payment.Transaction,
		order.Payment.RequestID,
		order.Payment.Currency,
		order.Payment.Provider,
		order.Payment.Amount,
		order.Payment.PaymentDT,
		order.Payment.Bank,
		order.Payment.DeliveryCost,
		order.Payment.GoodsTotal,
		order.Payment.CustomFee,
	)
	if err != nil {
		return fmt.Errorf("error creating payments: %w", err)
	}
	rowsAffected, err = res.RowsAffected()
	if err != nil {
		return fmt.Errorf("error getting payment rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("error creating payments: no rows affected")
	}

	query = `
INSERT INTO items (
    order_uid, chrt_id, track_number, price, rid,
    name, sale, size, total_price, nm_id, brand, status
) VALUES (
    $1, $2, $3, $4, $5,
    $6, $7, $8, $9, $10, $11, $12
)
ON CONFLICT (order_uid, chrt_id) DO UPDATE
SET
    track_number = EXCLUDED.track_number,
    price        = EXCLUDED.price,
    rid          = EXCLUDED.rid,
    "name"         = EXCLUDED."name",
    sale         = EXCLUDED.sale,
    "size"         = EXCLUDED."size",
    total_price  = EXCLUDED.total_price,
    nm_id        = EXCLUDED.nm_id,
    brand        = EXCLUDED.brand,
    status       = EXCLUDED.status;
`
	stmt, err := tx.PrepareContext(ctx, query)
	if err != nil {
		return fmt.Errorf("prepare items statement failed: %w", err)
	}
	defer stmt.Close()
	for _, item := range order.Items {
		res, err := stmt.ExecContext(ctx,
			order.OrderUID,
			item.ChrtID,
			item.TrackNumber,
			item.Price,
			item.Rid,
			item.Name,
			item.Sale,
			item.Size,
			item.TotalPrice,
			item.NmID,
			item.Brand,
			item.Status,
		)
		if err != nil {
			return fmt.Errorf("insert/update item failed: %w", err)
		}
		rowsAffected, err := res.RowsAffected()
		if err != nil {
			return fmt.Errorf("error getting items rows affected: %w", err)
		}
		if rowsAffected == 0 {
			return fmt.Errorf("error insert/update items: no rows affected")
		}
	}
	err = tx.Commit()
	if err != nil {
		return fmt.Errorf("error committing transaction: %w", err)
	}
	return nil
}
