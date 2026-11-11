package testkit

import (
	"context"
	"encoding/json"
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

func (k *Kit) StandartAssert(t *testing.T, resp *http.Response, responseCode string) {
	defer resp.Body.Close()

	var body response.Response
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&body))
	require.Equal(t, true, body.Status)
	require.Equal(t, responseCode, body.Code)
}
