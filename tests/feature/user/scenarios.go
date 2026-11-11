package user

import (
	"crypto/rand"
	"encoding/json"
	"net/http"
	"order-flow/internal/config/response"
	"order-flow/internal/modules/user/infrastructure/dto"
	"order-flow/tests/testkit"
	"testing"

	"github.com/stretchr/testify/require"
)

func Run(t *testing.T, kit *testkit.Kit) {
	t.Run("USER REGISTER SUCCESS", func(t *testing.T) { registerSuccess(t, kit) })
	t.Run("USER REGISTER ERROR", func(t *testing.T) { registerError(t, kit) })
	t.Run("USER LOGIN SUCCESS", func(t *testing.T) { loginSuccess(t, kit) })
	t.Run("USER LOGIN ERROR", func(t *testing.T) { loginError(t, kit) })
	t.Run("USER INFO SUCCESS", func(t *testing.T) { infoSuccess(t, kit) })
	t.Run("USER INFO EMPTY TOKEN", func(t *testing.T) { errorLogin(t, kit) })
	t.Run("USER INFO INVALID TOKEN", func(t *testing.T) { badToken(t, kit) })
}

func infoSuccess(t *testing.T, kit *testkit.Kit) {
	resp, err := kit.Get("/user/info", testkit.As(kit.ClientUser))
	require.NoError(t, err)
	body := kit.StandartAssert(t, resp, "USER_EXISTS")
	u := testkit.DecodeData[dto.User](t, body)
	require.Equal(t, kit.ClientUser.ID, u.ID)
	require.Equal(t, kit.ClientUser.Login, u.Login)
}

func registerSuccess(t *testing.T, kit *testkit.Kit) {
	payload := dto.CreateUserRequestDTO{Name: "Test user", Login: rand.Text(), Password: rand.Text(), Role: dto.ClientRole}
	resp, err := kit.Post("/user/register", payload)
	require.NoError(t, err)
	u := testkit.DecodeData[dto.CreateUserResponseDTO](t, kit.StandartAssert(t, resp, "USER_REGISTRATION"))
	require.Positive(t, u.ID)
	require.Equal(t, payload.Login, u.Login)
	require.Equal(t, payload.Role, u.Role)
	var login, password string
	require.NoError(t, kit.Pool.QueryRow(t.Context(), `SELECT login, password FROM users WHERE id=$1`, u.ID).Scan(&login, &password))
	require.Equal(t, payload.Login, login)
	require.Equal(t, (dto.User{}).Hash(payload.Password), password)
}

func registerError(t *testing.T, kit *testkit.Kit) {
	for _, payload := range []any{"{", dto.CreateUserRequestDTO{}} {
		resp, err := kit.Post("/user/register", payload)
		require.NoError(t, err)
		kit.ErrorAssert(t, resp, http.StatusBadRequest, "VALIDATION_ERROR")
	}
	u := kit.Factory.CreateUser(t, t.Context())
	resp, err := kit.Post("/user/register", dto.CreateUserRequestDTO{Name: u.Name, Login: u.Login, Password: "password", Role: dto.ClientRole})
	require.NoError(t, err)
	kit.ErrorAssert(t, resp, http.StatusOK, "DUPLICATION")
}

func loginSuccess(t *testing.T, kit *testkit.Kit) {
	u := kit.Factory.CreateUser(t, t.Context())
	resp, err := kit.Post("/user/login", dto.LoginRequestDTO{Login: u.Login, Password: u.Password})
	require.NoError(t, err)
	token := testkit.DecodeData[dto.LoginResponseDTO](t, kit.StandartAssert(t, resp, "AUTHORIZED"))
	require.NotEmpty(t, token.APIKey)
	resp, err = kit.Get("/user/info", testkit.Bearer(token.APIKey))
	require.NoError(t, err)
	info := testkit.DecodeData[dto.User](t, kit.StandartAssert(t, resp, "USER_EXISTS"))
	require.Equal(t, u.ID, info.ID)
}

func loginError(t *testing.T, kit *testkit.Kit) {
	for _, payload := range []any{"{", dto.LoginRequestDTO{}} {
		resp, err := kit.Post("/user/login", payload)
		require.NoError(t, err)
		kit.ErrorAssert(t, resp, http.StatusBadRequest, "VALIDATION_ERROR")
	}
	for _, login := range []string{kit.ClientUser.Login, rand.Text()} {
		resp, err := kit.Post("/user/login", dto.LoginRequestDTO{Login: login, Password: "wrong-password"})
		require.NoError(t, err)
		kit.ErrorAssert(t, resp, http.StatusOK, "UNAUTHORIZATION")
	}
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
