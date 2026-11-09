package testkit

import (
	"context"
	"crypto/rand"
	"order-flow/internal/config"
	userdto "order-flow/internal/modules/user/infrastructure/dto"
	"order-flow/tests/factory"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Kit struct {
	Factory    *factory.Factory
	Pool       *pgxpool.Pool
	ClientUser *userdto.User
	SellerUser *userdto.User
	AdminUser  *userdto.User
	BaseURL    string
}

// const dsn string = "postgres://postgres:postgres@db:5432/order-flow?sslmode=disable"
const dsn string = "postgres://postgres:postgres@localhost:5433/order-flow?sslmode=disable"

func NewTestKit(t *testing.T) *Kit {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create test pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("connect to test database: %v", err)
	}

	return &Kit{
		Factory:    factory.New(pool),
		Pool:       pool,
		AdminUser:  createUser(t, ctx, pool, userdto.AdminRole),
		SellerUser: createUser(t, ctx, pool, userdto.SellerRole),
		ClientUser: createUser(t, ctx, pool, userdto.ClientRole),
		BaseURL:    config.Env.TestAppURL,
	}
}

func createUser(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	role userdto.Role,
) *userdto.User {
	t.Helper()

	password := rand.Text()
	apiKeyHash := rand.Text()

	user := &userdto.User{
		Login: "TEST-" + string(role) + "-" + rand.Text(),
		Name:  "Test " + string(role),
		Role:  role,
	}
	user.Password = user.Hash(password)
	user.APIKeyHash = user.Hash(apiKeyHash)

	err := pool.QueryRow(ctx, `
		INSERT INTO users (login, name, password, role, api_key_hash)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`,
		user.Login,
		user.Name,
		user.Password,
		user.Role,
		user.APIKeyHash,
	).Scan(&user.ID, &user.CreatedAt, &user.UpdatedAt)

	if err != nil {
		t.Fatalf("create test user %s: %v", role, err)
	}

	user.Password = password
	user.APIKeyHash = apiKeyHash

	return user
}
