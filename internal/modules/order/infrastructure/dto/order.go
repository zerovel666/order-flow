package dto

import (
	"order-flow/internal/modules/product/infrastructure/dto"
	"time"
)

type OrderStatus string

const (
	REJECTED  OrderStatus = "rejected"
	CONFIRMED OrderStatus = "confirmed"
	PENDING   OrderStatus = "pending"
)

type Order struct {
	ID              string       `db:"id"`
	UserID          int          `db:"user_id"`
	Status          OrderStatus  `db:"status"`
	TotalAmount     int          `db:"total_amount"`
	Currency        dto.Currency `db:"currency"`
	RejectionReason *string      `db:"rejection_reason"`
	CreatedAt       time.Time    `db:"created_at"`
	UpdatedAt       time.Time    `db:"updated_at"`
}

type OrderItem struct {
	OrderId   string `db:"order_id"`
	ProductId int    `db:"product_id"`
	Quantity  int    `db:"quantity"`
	UnitPrice int    `db:"unit_price"`
}

type OrderWithItems struct {
	Order
	Items []OrderItem
}
