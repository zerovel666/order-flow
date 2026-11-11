package factory

import (
	"context"
	orderdto "order-flow/internal/modules/order/infrastructure/dto"
	productdto "order-flow/internal/modules/product/infrastructure/dto"
	"testing"

	"github.com/stretchr/testify/require"
)

func (f *Factory) CreateOrder(t *testing.T, ctx context.Context, userID int, product productdto.ProductWithInventory) orderdto.OrderWithItems {
	t.Helper()
	order := orderdto.OrderWithItems{Order: orderdto.Order{UserID: userID, Status: orderdto.PENDING, TotalAmount: product.Price * 2, Currency: product.Currency}}
	tx, err := f.pool.Begin(ctx)
	require.NoError(t, err)
	defer tx.Rollback(context.Background())
	require.NoError(t, tx.QueryRow(ctx, `INSERT INTO orders (user_id, status, total_amount, currency) VALUES ($1,$2,$3,$4) RETURNING id, created_at, updated_at`, userID, order.Status, order.TotalAmount, order.Currency).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt))
	item := orderdto.OrderItem{OrderId: order.ID, ProductId: product.ID, Quantity: 2, UnitPrice: product.Price}
	_, err = tx.Exec(ctx, `INSERT INTO order_items (order_id, product_id, quantity, unit_price) VALUES ($1,$2,$3,$4)`, item.OrderId, item.ProductId, item.Quantity, item.UnitPrice)
	require.NoError(t, err)
	require.NoError(t, tx.Commit(ctx))
	order.Items = []orderdto.OrderItem{item}
	return order
}
