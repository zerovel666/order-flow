package feature

import (
	featureProduct "order-flow/tests/feature/product"
	"order-flow/tests/testkit"
	"testing"
)

func TestFeatures(t *testing.T) {
	kit := testkit.NewTestKit(t)

	t.Run("products", func(t *testing.T) {
		featureProduct.Run(t, kit)
	})
}
