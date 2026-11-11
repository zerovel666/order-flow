package feature

import (
	featureAccess "order-flow/tests/feature/access"
	featureHealth "order-flow/tests/feature/health"
	featureOrder "order-flow/tests/feature/order"
	featureProduct "order-flow/tests/feature/product"
	featureUser "order-flow/tests/feature/user"
	"order-flow/tests/testkit"
	"testing"
)

func TestFeatures(t *testing.T) {
	kit := testkit.NewTestKit(t)

	t.Run("products", func(t *testing.T) {
		featureProduct.Run(t, kit)
	})
	t.Run("users", func(t *testing.T) {
		featureUser.Run(t, kit)
	})
	t.Run("orders", func(t *testing.T) { featureOrder.Run(t, kit) })
	t.Run("access", func(t *testing.T) { featureAccess.Run(t, kit) })
	t.Run("health", func(t *testing.T) { featureHealth.Run(t, kit) })
}
