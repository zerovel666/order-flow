package feature

import (
	"order-flow/internal/config"
	"order-flow/tests/feature/product"
	"order-flow/tests/testkit"
	"testing"
)

func TestFeatures(t *testing.T) {
	t.Chdir("../..")
	_, err := config.Load()
	if err != nil {
		t.Fatal("ENV NOT UPLOADED: ", err)
	}
	kit := testkit.NewTestKit(t)

	t.Run("products", func(t *testing.T) {
		product.Run(t, kit)
	})
}
