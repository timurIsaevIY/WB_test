package models

import (
	"errors"
	"fmt"
	"time"
)

type Order struct {
	OrderUID          string    `json:"order_uid"`
	TrackNumber       string    `json:"track_number"`
	Entry             string    `json:"entry"`
	Delivery          Delivery  `json:"delivery"`
	Payment           Payment   `json:"payment"`
	Items             []Item    `json:"items"`
	Locale            string    `json:"locale"`
	InternalSignature string    `json:"internal_signature"`
	CustomerID        string    `json:"customer_id"`
	DeliveryService   string    `json:"delivery_service"`
	ShardKey          string    `json:"shardkey"`
	SmID              int       `json:"sm_id"`
	DateCreated       time.Time `json:"date_created"`
	OofShard          string    `json:"oof_shard"`
}

type Delivery struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Zip     string `json:"zip"`
	City    string `json:"city"`
	Address string `json:"address"`
	Region  string `json:"region"`
	Email   string `json:"email"`
}

type Payment struct {
	Transaction  string `json:"transaction"`
	RequestID    string `json:"request_id"`
	Currency     string `json:"currency"`
	Provider     string `json:"provider"`
	Amount       int    `json:"amount"`
	PaymentDT    int64  `json:"payment_dt"`
	Bank         string `json:"bank"`
	DeliveryCost int    `json:"delivery_cost"`
	GoodsTotal   int    `json:"goods_total"`
	CustomFee    int    `json:"custom_fee"`
}

type Item struct {
	ChrtID      int64  `json:"chrt_id"`
	TrackNumber string `json:"track_number"`
	Price       int    `json:"price"`
	Rid         string `json:"rid"`
	Name        string `json:"name"`
	Sale        int    `json:"sale"`
	Size        string `json:"size"`
	TotalPrice  int    `json:"total_price"`
	NmID        int64  `json:"nm_id"`
	Brand       string `json:"brand"`
	Status      int    `json:"status"`
}

func (o *Order) Validate() error {
	if o.OrderUID == "" {
		return errors.New("order_uid is required")
	}
	if o.TrackNumber == "" {
		return errors.New("track_number is required")
	}
	if o.DeliveryService == "" {
		return errors.New("delivery_service is required")
	}
	if o.CustomerID == "" {
		return errors.New("customer_id is required")
	}
	if err := o.Delivery.Validate(); err != nil {
		return fmt.Errorf("delivery: %w", err)
	}
	if err := o.Payment.Validate(); err != nil {
		return fmt.Errorf("payment: %w", err)
	}
	if len(o.Items) == 0 {
		return errors.New("items list is empty")
	}
	for i, item := range o.Items {
		if err := item.Validate(); err != nil {
			return fmt.Errorf("item[%d]: %w", i, err)
		}
	}
	return nil
}

func (d *Delivery) Validate() error {
	if d.Name == "" {
		return errors.New("name is required")
	}
	if d.Phone == "" {
		return errors.New("phone is required")
	}
	return nil
}

func (p *Payment) Validate() error {
	if p.Transaction == "" {
		return errors.New("transaction is required")
	}
	if p.Amount < 0 || p.DeliveryCost < 0 || p.GoodsTotal < 0 || p.CustomFee < 0 {
		return errors.New("amount, delivery_cost, goods_total, custom_fee must be non-negative")
	}
	return nil
}

func (i *Item) Validate() error {
	if i.Price < 0 || i.TotalPrice < 0 {
		return errors.New("price and total_price must be non-negative")
	}
	if i.Sale < 0 || i.Sale > 100 {
		return errors.New("sale must be in [0, 100]")
	}
	return nil
}
