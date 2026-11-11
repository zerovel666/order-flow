package product

import (
	"crypto/rand"
	"fmt"
	"net/http"
	"order-flow/internal/modules/product/infrastructure/dto"
	"order-flow/tests/testkit"
	"testing"

	"github.com/stretchr/testify/require"
)

func Run(t *testing.T, kit *testkit.Kit) {
	t.Run("PRODUCT ALL SUCCESS", func(t *testing.T) { productAllSuccess(t, kit) })
	t.Run("PRODUCT CREATE SUCCESS", func(t *testing.T) { productCreateSuccess(t, kit) })
	t.Run("PRODUCT DEACTIVATED SUCCESS", func(t *testing.T) { productUnactiveSuccess(t, kit) })
	t.Run("PRODUCT UNACTIVE LIST SUCCESS", func(t *testing.T) { productUnactiveListSuccess(t, kit) })
	t.Run("PRODUCT CREATE ERROR", func(t *testing.T) { productCreateError(t, kit) })
	t.Run("PRODUCT DEACTIVATED ERROR", func(t *testing.T) { productUnactiveError(t, kit) })
}

func productAllSuccess(t *testing.T, kit *testkit.Kit) {
	product := kit.Factory.CreateProduct(t, t.Context())
	resp, err := kit.Get("/product", testkit.As(kit.ClientUser))
	require.NoError(t, err)
	products := testkit.DecodeData[[]dto.ProductWithInventory](t, kit.StandartAssert(t, resp, "PRODUCTS_LIST"))
	for _, got := range products {
		if got.ID == product.ID {
			require.Equal(t, product.Sku, got.Sku)
			require.Equal(t, product.Inventory.AvailableQuantity, got.Inventory.AvailableQuantity)
			return
		}
	}
	t.Fatal("created product is missing from the list")
}

func productCreateSuccess(t *testing.T, kit *testkit.Kit) {
	payload := dto.CreateProductRequestDTO{
		Sku:               rand.Text(),
		Name:              rand.Text(),
		Price:             1500,
		Currency:          dto.KZTCurrency,
		AvailableQuantity: 10,
	}
	resp, err := kit.Post("/product", payload, testkit.As(kit.SellerUser))
	require.NoError(t, err)
	p := testkit.DecodeData[dto.CreateProductResponseDTO](t, kit.StandartAssert(t, resp, "PRODUCT_CREATED"))
	require.Equal(t, payload.Sku, p.Sku)
	require.Equal(t, payload.Price, p.Price)
	require.Equal(t, payload.AvailableQuantity, p.Inventory.AvailableQuantity)
	var quantity int
	require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT available_quantity FROM inventory WHERE product_id=$1`, p.ID).Scan(&quantity))
	require.Equal(t, payload.AvailableQuantity, quantity)
}

func productUnactiveSuccess(t *testing.T, kit *testkit.Kit) {
	product := kit.Factory.CreateProduct(t, t.Context())
	resp, err := kit.Delete(
		fmt.Sprintf("/product/%d", product.ID),
		nil,
		testkit.As(kit.SellerUser),
	)
	require.NoError(t, err)
	kit.StandartAssert(t, resp, "PRODUCT_DEACTIVATED")
	var active bool
	require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT is_active FROM products WHERE id=$1`, product.ID).Scan(&active))
	require.False(t, active)
}

func productUnactiveListSuccess(t *testing.T, kit *testkit.Kit) {
	p := kit.Factory.CreateProduct(t, t.Context(), func(p *dto.ProductWithInventory) { p.IsActive = false })
	resp, err := kit.Get("/product/unactive", testkit.As(kit.SellerUser))
	require.NoError(t, err)
	products := testkit.DecodeData[[]dto.Product](t, kit.StandartAssert(t, resp, "PRODUCTS_LIST"))
	found := false
	for _, product := range products {
		require.False(t, product.IsActive)
		found = found || product.ID == p.ID
	}
	require.True(t, found)
}

func productCreateError(t *testing.T, kit *testkit.Kit) {
	for _, payload := range []any{"{", dto.CreateProductRequestDTO{}} {
		resp, err := kit.Post("/product", payload, testkit.As(kit.SellerUser))
		require.NoError(t, err)
		kit.ErrorAssert(t, resp, http.StatusBadRequest, "VALIDATION_ERROR")
	}
	p := kit.Factory.CreateProduct(t, t.Context())
	resp, err := kit.Post("/product", dto.CreateProductRequestDTO{Sku: p.Sku, Name: p.Name, Price: p.Price, Currency: p.Currency, AvailableQuantity: 10}, testkit.As(kit.SellerUser))
	require.NoError(t, err)
	kit.ErrorAssert(t, resp, http.StatusOK, "DUPLICATION")
}

func productUnactiveError(t *testing.T, kit *testkit.Kit) {
	for _, id := range []string{"abc", "0", "-1"} {
		resp, err := kit.Delete("/product/"+id, nil, testkit.As(kit.SellerUser))
		require.NoError(t, err)
		kit.ErrorAssert(t, resp, http.StatusBadRequest, "VALIDATION_ERROR")
	}
	resp, err := kit.Delete("/product/9223372036854775807", nil, testkit.As(kit.SellerUser))
	require.NoError(t, err)
	kit.ErrorAssert(t, resp, http.StatusOK, "NOT_FOUND")
}
