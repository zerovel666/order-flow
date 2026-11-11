package feature

import (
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
}
