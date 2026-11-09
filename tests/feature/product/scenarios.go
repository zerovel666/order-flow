package product

import (
	"net/http"
	"order-flow/tests/testkit"
	"testing"
)

var kit *testkit.Kit

func Run(t *testing.T, testkit *testkit.Kit) {
	kit = testkit
	t.Run("CREATE PRODUCT", productAll)
}

func productAll(t *testing.T) {
	kit.Factory.CreateProduct(t, t.Context())
	req, err := http.NewRequestWithContext(
		t.Context(),
		http.MethodGet,
		kit.BaseURL+"/product",
		nil,
	)
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Authorization", "Bearer "+kit.ClientUser.APIKeyHash)
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected status: %d", resp.StatusCode)
	}
}
