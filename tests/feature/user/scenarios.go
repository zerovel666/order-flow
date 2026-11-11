package user

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"order-flow/internal/config/response"
	"order-flow/tests/testkit"
	"testing"

	"github.com/stretchr/testify/require"
)

func Run(t *testing.T, kit *testkit.Kit) {
	t.Run("USER INFO SUCCESS", func(t *testing.T) { infoSuccess(t, kit) })
	t.Run("USER INFO EMPTY TOKEN", func(t *testing.T) { errorLogin(t, kit) })
	t.Run("USER INFO INVALID TOKEN", func(t *testing.T) { badToken(t, kit) })
}

func infoSuccess(t *testing.T, kit *testkit.Kit) {
	resp, err := kit.Get("/user/info", testkit.As(kit.ClientUser))
	require.NoError(t, err)
	kit.StandartAssert(t, resp, "USER_EXISTS")
}

func errorLogin(t *testing.T, kit *testkit.Kit) {
	resp, err := kit.Get("/user/info")
	require.NoError(t, err)

	defer resp.Body.Close()
	var body response.Response
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	require.Equal(t, false, body.Status)
	require.Equal(t, "UNAUTHORIZATION", body.Code)
}

func badToken(t *testing.T, kit *testkit.Kit) {
	resp, err := kit.Get("/user/info", testkit.Bearer(rand.Text()))
	require.NoError(t, err)

	defer resp.Body.Close()
	var body response.Response
	require.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))

	require.Equal(t, false, body.Status)
	require.Equal(t, "UNAUTHORIZATION", body.Code)
}
