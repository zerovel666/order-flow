package product

import (
	"crypto/rand"
	"fmt"
	mathRand "math/rand"
	"order-flow/internal/modules/product/infrastructure/dto"
	"order-flow/tests/testkit"
	"testing"

	"github.com/stretchr/testify/require"
)

func Run(t *testing.T, kit *testkit.Kit) {
	t.Run("PRODUCT ALL SUCCESS", func(t *testing.T) { productAllSuccess(t, kit) })
	t.Run("PRODUCT CREATE SUCCESS", func(t *testing.T) { productCreateSuccess(t, kit) })
	t.Run("PRODUCT DEACTIVATED SUCCESS", func(t *testing.T) { productUnactiveSuccess(t, kit) })
}

func productAllSuccess(t *testing.T, kit *testkit.Kit) {
	kit.Factory.CreateProduct(t, t.Context())
	resp, err := kit.Get("/product", testkit.As(kit.ClientUser))
	require.NoError(t, err)
	kit.StandartAssert(t, resp, "PRODUCTS_LIST")
}

func productCreateSuccess(t *testing.T, kit *testkit.Kit) {
	payload := dto.CreateProductRequestDTO{
		Sku:               rand.Text(),
		Name:              rand.Text(),
		Price:             mathRand.Int(),
		Currency:          dto.KZTCurrency,
		AvailableQuantity: mathRand.Int(),
	}
	resp, err := kit.Post("/product", payload, testkit.As(kit.SellerUser))
	require.NoError(t, err)
	kit.StandartAssert(t, resp, "PRODUCT_CREATED")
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
}
