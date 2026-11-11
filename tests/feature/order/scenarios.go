package order

import (
	"context"
	"github.com/stretchr/testify/require"
	"net/http"
	orderdto "order-flow/internal/modules/order/infrastructure/dto"
	productdto "order-flow/internal/modules/product/infrastructure/dto"
	userdto "order-flow/internal/modules/user/infrastructure/dto"
	"order-flow/tests/testkit"
	"testing"
	"time"
)

func Run(t *testing.T, kit *testkit.Kit) {
	t.Run("ORDER CREATE SUCCESS", func(t *testing.T) { createSuccess(t, kit) })
	t.Run("ORDER CREATE VALIDATION ERROR", func(t *testing.T) { createValidationError(t, kit) })
	t.Run("ORDER CREATE STOCK ERROR", func(t *testing.T) { createStockError(t, kit) })
	t.Run("ORDER HISTORY SUCCESS", func(t *testing.T) { historySuccess(t, kit) })
	t.Run("ORDER PENDING SUCCESS", func(t *testing.T) { pendingSuccess(t, kit) })
	t.Run("ORDER DETAIL SUCCESS", func(t *testing.T) { detailSuccess(t, kit) })
	t.Run("ORDER DETAIL ERROR", func(t *testing.T) { detailError(t, kit) })
	t.Run("ORDER REJECT SUCCESS", func(t *testing.T) { rejectSuccess(t, kit) })
	t.Run("ORDER REJECT ERROR", func(t *testing.T) { rejectError(t, kit) })
}

func client(t *testing.T, kit *testkit.Kit) *userdto.User {
	t.Helper()
	return kit.Factory.CreateUser(t, t.Context(), func(u *userdto.User) { u.Role = userdto.ClientRole })
}

func createSuccess(t *testing.T, kit *testkit.Kit) {
	u := client(t, kit)
	p := kit.Factory.CreateProduct(t, t.Context(), func(p *productdto.ProductWithInventory) { p.Price = 100 })
	p2 := kit.Factory.CreateProduct(t, t.Context(), func(p *productdto.ProductWithInventory) { p.Price = 250 })
	resp, err := kit.Post("/order", []orderdto.CreateOrderRequestDTO{{ProductID: p.ID, Quantity: 2}, {ProductID: p2.ID, Quantity: 3}}, testkit.As(u))
	require.NoError(t, err)
	order := testkit.DecodeData[orderdto.OrderWithItems](t, kit.StandartAssert(t, resp, "ORDER_CREATED"))
	require.NotEmpty(t, order.ID)
	require.Equal(t, u.ID, order.UserID)
	require.Equal(t, orderdto.PENDING, order.Status)
	require.ElementsMatch(t, []orderdto.OrderItem{
		{OrderId: order.ID, ProductId: p.ID, Quantity: 2, UnitPrice: 100},
		{OrderId: order.ID, ProductId: p2.ID, Quantity: 3, UnitPrice: 250},
	}, order.Items)
	t.Run("TOTAL", func(t *testing.T) {
		require.Equal(t, 950, order.TotalAmount)
		var total int
		require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT total_amount FROM orders WHERE id=$1`, order.ID).Scan(&total))
		require.Equal(t, 950, total)
	})
	t.Run("INVENTORY", func(t *testing.T) {
		var quantity int
		require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT available_quantity FROM inventory WHERE product_id=$1`, p.ID).Scan(&quantity))
		require.Equal(t, 8, quantity)
		require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT available_quantity FROM inventory WHERE product_id=$1`, p2.ID).Scan(&quantity))
		require.Equal(t, 7, quantity)
	})
}

func createValidationError(t *testing.T, kit *testkit.Kit) {
	for _, tc := range []struct {
		name string
		body any
	}{
		{"MALFORMED JSON", "{"},
		{"MISSING FIELDS", []orderdto.CreateOrderRequestDTO{{}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			u := client(t, kit)
			resp, err := kit.Post("/order", tc.body, testkit.As(u))
			require.NoError(t, err)
			// Even a rejected request must not create an order.
			t.Cleanup(func() {
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				var count int
				require.NoError(t, kit.Pool.QueryRow(ctx, `SELECT count(*) FROM orders WHERE user_id=$1`, u.ID).Scan(&count))
				require.Zero(t, count)
			})
			kit.ErrorAssert(t, resp, http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
}

func createStockError(t *testing.T, kit *testkit.Kit) {
	u := client(t, kit)
	p := kit.Factory.CreateProduct(t, t.Context())
	p2 := kit.Factory.CreateProduct(t, t.Context())
	resp, err := kit.Post("/order", []orderdto.CreateOrderRequestDTO{{ProductID: p.ID, Quantity: 2}, {ProductID: p2.ID, Quantity: 11}}, testkit.As(u))
	require.NoError(t, err)
	kit.ErrorAssert(t, resp, http.StatusOK, "INSUFFICIENT_STOCK")
	var count, quantity int
	require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT count(*) FROM orders WHERE user_id=$1`, u.ID).Scan(&count))
	require.Zero(t, count)
	require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT count(*) FROM order_items WHERE product_id IN ($1,$2)`, p.ID, p2.ID).Scan(&count))
	require.Zero(t, count)
	require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT available_quantity FROM inventory WHERE product_id=$1`, p.ID).Scan(&quantity))
	require.Equal(t, 10, quantity)
}

func historySuccess(t *testing.T, kit *testkit.Kit) {
	u := client(t, kit)
	p := kit.Factory.CreateProduct(t, t.Context())
	order := kit.Factory.CreateOrder(t, t.Context(), u.ID, p)
	kit.Factory.CreateOrder(t, t.Context(), kit.ClientUser.ID, p)
	resp, err := kit.Get("/order/history", testkit.As(u))
	require.NoError(t, err)
	orders := testkit.DecodeData[[]orderdto.Order](t, kit.StandartAssert(t, resp, "GET_HISTORY"))
	require.Len(t, orders, 1)
	require.Equal(t, order.ID, orders[0].ID)
	require.Equal(t, u.ID, orders[0].UserID)
}

func pendingSuccess(t *testing.T, kit *testkit.Kit) {
	p := kit.Factory.CreateProduct(t, t.Context())
	order := kit.Factory.CreateOrder(t, t.Context(), kit.ClientUser.ID, p)
	confirmed := kit.Factory.CreateOrder(t, t.Context(), kit.ClientUser.ID, p)
	_, err := kit.Pool.Exec(t.Context(), `UPDATE orders SET status='confirmed' WHERE id=$1`, confirmed.ID)
	require.NoError(t, err)
	resp, err := kit.Get("/order/pending", testkit.As(kit.SellerUser))
	require.NoError(t, err)
	orders := testkit.DecodeData[[]orderdto.Order](t, kit.StandartAssert(t, resp, "ORDER_RECIVED"))
	found := false
	for _, got := range orders {
		require.Equal(t, orderdto.PENDING, got.Status)
		require.NotEqual(t, confirmed.ID, got.ID)
		found = found || got.ID == order.ID
	}
	require.True(t, found)
}

func detailSuccess(t *testing.T, kit *testkit.Kit) {
	order := kit.Factory.CreateOrder(t, t.Context(), kit.ClientUser.ID, kit.Factory.CreateProduct(t, t.Context()))
	for _, u := range []*userdto.User{kit.ClientUser, kit.SellerUser, kit.AdminUser} {
		t.Run(string(u.Role), func(t *testing.T) {
			resp, err := kit.Get("/order/"+order.ID+"/detail", testkit.As(u))
			require.NoError(t, err)
			items := testkit.DecodeData[[]orderdto.OrderItem](t, kit.StandartAssert(t, resp, "ORDER_ITEMS_RECIVED"))
			require.Equal(t, order.Items, items)
		})
	}
}

func detailError(t *testing.T, kit *testkit.Kit) {
	order := kit.Factory.CreateOrder(t, t.Context(), kit.ClientUser.ID, kit.Factory.CreateProduct(t, t.Context()))
	resp, err := kit.Get("/order/"+order.ID+"/detail", testkit.As(client(t, kit)))
	require.NoError(t, err)
	kit.ErrorAssert(t, resp, http.StatusOK, "ORDER_ITEMS_NOT_EXISTS")
	// The seller must also receive an error for a nonexistent order.
	resp, err = kit.Get("/order/00000000-0000-0000-0000-000000000000/detail", testkit.As(kit.SellerUser))
	require.NoError(t, err)
	kit.ErrorAssert(t, resp, http.StatusOK, "ORDER_ITEMS_NOT_EXISTS")
}

func rejectSuccess(t *testing.T, kit *testkit.Kit) {
	for _, u := range []*userdto.User{kit.ClientUser, kit.SellerUser, kit.AdminUser} {
		t.Run(string(u.Role), func(t *testing.T) {
			order := kit.Factory.CreateOrder(t, t.Context(), kit.ClientUser.ID, kit.Factory.CreateProduct(t, t.Context()))
			resp, err := kit.Delete("/order/"+order.ID+"/rejected", nil, testkit.As(u))
			require.NoError(t, err)
			kit.StandartAssert(t, resp, "ORDER_REJECTED")
			var status, reason string
			require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT status, rejection_reason FROM orders WHERE id=$1`, order.ID).Scan(&status, &reason))
			require.Equal(t, string(orderdto.REJECTED), status)
			require.NotEmpty(t, reason)
		})
	}
}

func rejectError(t *testing.T, kit *testkit.Kit) {
	order := kit.Factory.CreateOrder(t, t.Context(), kit.ClientUser.ID, kit.Factory.CreateProduct(t, t.Context()))
	resp, err := kit.Delete("/order/"+order.ID+"/rejected", nil, testkit.As(client(t, kit)))
	require.NoError(t, err)
	kit.ErrorAssert(t, resp, http.StatusOK, "PERMISSION_DENIED")
	var status string
	require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT status FROM orders WHERE id=$1`, order.ID).Scan(&status))
	require.Equal(t, string(orderdto.PENDING), status)
	resp, err = kit.Delete("/order/00000000-0000-0000-0000-000000000000/rejected", nil, testkit.As(kit.SellerUser))
	require.NoError(t, err)
	kit.ErrorAssert(t, resp, http.StatusOK, "NOT_FOUND")
}
