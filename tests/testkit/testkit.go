package testkit

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"order-flow/internal/api"
	"order-flow/internal/app"
	"order-flow/internal/config/response"
	"order-flow/internal/db"
	userdto "order-flow/internal/modules/user/infrastructure/dto"
	"order-flow/migration"
	"order-flow/tests/factory"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/stretchr/testify/require"
)

type Kit struct {
	Factory    *factory.Factory
	Pool       *pgxpool.Pool
	ClientUser *userdto.User
	SellerUser *userdto.User
	AdminUser  *userdto.User
	BaseURL    string
	Client     *http.Client
	ctx        context.Context
}

const defaultDSN string = "postgres://postgres:postgres@localhost:5434/order-flow-test?sslmode=disable"

func NewTestKit(t *testing.T) *Kit {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, defaultDSN)
	if err != nil {
		t.Fatalf("create test pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	sqlDB := stdlib.OpenDBFromPool(pool)
	t.Cleanup(func() { _ = sqlDB.Close() })
	if err := migration.RunMigrations(ctx, sqlDB); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	application := &app.App{
		Ctx:       t.Context(),
		Logger:    log.Default(),
		TxManager: db.NewTxManager(pool),
	}
	server := httptest.NewServer(api.NewRouter(application))
	t.Cleanup(server.Close)
	client := server.Client()
	client.Timeout = 10 * time.Second

	factory := factory.New(pool)

	return &Kit{
		Factory: factory,
		Pool:    pool,
		AdminUser: factory.CreateUser(t, ctx, func(u *userdto.User) {
			u.Role = userdto.AdminRole
		}),
		SellerUser: factory.CreateUser(t, ctx, func(u *userdto.User) {
			u.Role = userdto.SellerRole
		}),
		ClientUser: factory.CreateUser(t, ctx, func(u *userdto.User) {
			u.Role = userdto.ClientRole
		}),
		BaseURL: server.URL,
		Client:  client,
		ctx:     t.Context(),
	}
}

func (k *Kit) StandartAssert(t *testing.T, resp *http.Response, responseCode string) response.Response {
	t.Helper()
	return k.assertResponse(t, resp, http.StatusOK, true, responseCode)
}

func (k *Kit) ErrorAssert(t *testing.T, resp *http.Response, status int, code string) response.Response {
	t.Helper()
	return k.assertResponse(t, resp, status, false, code)
}

func (k *Kit) assertResponse(t *testing.T, resp *http.Response, status int, success bool, code string) response.Response {
	t.Helper()
	defer resp.Body.Close()

	var body response.Response
	decoder := json.NewDecoder(resp.Body)
	require.NoError(t, decoder.Decode(&body))
	require.Equal(t, status, resp.StatusCode, "%+v", body)
	require.Equal(t, success, body.Status, "%+v", body)
	require.Equal(t, code, body.Code)
	var extra any
	require.ErrorIs(t, decoder.Decode(&extra), io.EOF, "response must contain exactly one JSON value")
	return body
}

func DecodeData[T any](t *testing.T, body response.Response) T {
	t.Helper()
	data, err := json.Marshal(body.Data)
	require.NoError(t, err)
	var result T
	require.NoError(t, json.Unmarshal(data, &result))
	return result
}
