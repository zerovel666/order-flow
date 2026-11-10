package product

import (
	"encoding/json"
	"net/http"
	"order-flow/internal/config/response"
	"order-flow/tests/testkit"
	"testing"

	"github.com/stretchr/testify/require"
)

func Run(t *testing.T, kit *testkit.Kit) {
	t.Run("PRODUCT ALL SUCCESS", func(t *testing.T) { productAllSuccess(t, kit) })
}

func productAllSuccess(t *testing.T, kit *testkit.Kit) {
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

	resp, err := kit.Client.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	require.Equal(t, http.StatusOK, resp.StatusCode)

	var body response.Response

	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, "PRODUCTS_LIST", body.Code)
}
