package repository

import (
	"context"
	"order-flow/internal/db"
	"order-flow/internal/modules/order/infrastructure/dto"

	"github.com/jackc/pgx/v5"
)

type OrderRepository struct {
	*db.TxManager
}

func NewOrderRepository(txManager *db.TxManager) *OrderRepository {
	return &OrderRepository{TxManager: txManager}
}

func (r *OrderRepository) GetHistory(ctx context.Context, user_id int) ([]dto.Order, error) {
	rows, err := r.Executor(ctx).Query(ctx, `
		SELECT *
		FROM orders
		WHERE user_id = $1
		ORDER BY id DESC
	`, user_id)
	if err != nil {
		return nil, err
	}

	orders, err := pgx.CollectRows(rows, pgx.RowToStructByName[dto.Order])
	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (r *OrderRepository) CreateOrder(ctx context.Context, dto dto.Order) (dto.Order, error) {
	err := r.Executor(ctx).QueryRow(ctx, `
		INSERT INTO orders(user_id, status, total_amount, currency)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`, dto.UserID, dto.Status, dto.TotalAmount, dto.Currency,
	).Scan(&dto.ID, &dto.CreatedAt, &dto.UpdatedAt)

	return dto, err
}

func (r *OrderRepository) CreateOrderItem(ctx context.Context, item dto.OrderItem) (dto.OrderItem, error) {
	err := r.Executor(ctx).QueryRow(ctx, `
		INSERT INTO order_items(order_id, product_id, quantity, unit_price)
		VALUES ($1, $2, $3, $4)
		RETURNING order_id
	`, item.OrderId, item.ProductId, item.Quantity, item.UnitPrice).Scan(&item.OrderId)
	if err != nil {
		return dto.OrderItem{}, err
	}

	return item, nil
}

func (r *OrderRepository) UpdateOrder(ctx context.Context, o dto.Order) error {
	const query = `
		UPDATE orders
		SET status           = $2,
		    total_amount     = $3,
		    currency         = $4,
		    rejection_reason = $5,
		    updated_at       = now()
		WHERE id = $1`

	tag, err := r.Executor(ctx).Exec(ctx, query,
		o.ID,
		o.Status,
		o.TotalAmount,
		o.Currency,
		o.RejectionReason,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}

	return nil
}

func (r *OrderRepository) GetListToFulfill(ctx context.Context) ([]dto.Order, error) {
	rows, err := r.Executor(ctx).Query(ctx, `
		SELECT 
			id,
			user_id,
			status,
			total_amount,
			currency,
			rejection_reason,
			created_at,
			updated_at
		FROM orders
		WHERE status = $1
		ORDER BY created_at
	`, dto.PENDING)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []dto.Order
	for rows.Next() {
		var o dto.Order
		if err := rows.Scan(
			&o.ID,
			&o.UserID,
			&o.Status,
			&o.TotalAmount,
			&o.Currency,
			&o.RejectionReason,
			&o.CreatedAt,
			&o.UpdatedAt,
		); err != nil {
			return nil, err
		}
		orders = append(orders, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return orders, nil

}

func (r *OrderRepository) GetOrderItems(ctx context.Context, order_uuid string) ([]dto.OrderItem, error) {
	rows, err := r.Executor(ctx).Query(ctx, `
		SELECT *
		FROM order_items
		WHERE order_id = $1
	`, order_uuid)
	if err != nil {
		return nil, err
	}

	orders, err := pgx.CollectRows(rows, pgx.RowToStructByName[dto.OrderItem])
	if err != nil {
		return nil, err
	}

	return orders, nil
}

func (r *OrderRepository) GetById(ctx context.Context, order_uuid string) (*dto.Order, error) {
	var order dto.Order
	err := r.Executor(ctx).QueryRow(ctx, `
		SELECT 
			id,
			user_id,
			status,
			total_amount,
			currency,
			rejection_reason,
			created_at,
			updated_at
		FROM orders
		WHERE id = $1 
	`, order_uuid).Scan(
		&order.ID,
		&order.UserID,
		&order.Status,
		&order.TotalAmount,
		&order.Currency,
		&order.RejectionReason,
		&order.CreatedAt,
		&order.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &order, nil
}
