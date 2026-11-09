package product

import (
	"encoding/json"
	"net/http"
	"order-flow/internal/config/response"
	"order-flow/tests/testkit"
	"testing"

	"github.com/stretchr/testify/require"
)

var kit *testkit.Kit

func Run(t *testing.T, testkit *testkit.Kit) {
	kit = testkit
	t.Run("ALL PRODUCT", productAll)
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
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body response.Response

	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "PRODUCTS_LIST", body.Code)
}
