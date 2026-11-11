package health

import (
	"github.com/stretchr/testify/require"
	"net/http"
	"order-flow/tests/testkit"
	"testing"
)

func Run(t *testing.T, kit *testkit.Kit) {
	t.Run("HEALTH SUCCESS", func(t *testing.T) {
		resp, err := kit.Get("/health-check")
		require.NoError(t, err)
		kit.StandartAssert(t, resp, "SERVER_LIFE")
	})
	t.Run("HEALTH METHOD ERROR", func(t *testing.T) {
		resp, err := kit.Post("/health-check", nil)
		require.NoError(t, err)
		defer resp.Body.Close()
		require.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
		require.Contains(t, resp.Header.Get("Allow"), "GET")
	})
}
