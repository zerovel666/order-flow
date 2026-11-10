package factory

import (
	"context"
	"crypto/rand"
	mathRand "math/rand"
	"order-flow/internal/modules/user/infrastructure/dto"
	"testing"
)

func (f *Factory) CreateUser(
	t *testing.T,
	ctx context.Context,
	overrides ...func(*dto.User),
) *dto.User {
	t.Helper()

	password := rand.Text()
	apiKeyHash := rand.Text()

	roles := []dto.Role{dto.AdminRole, dto.ClientRole, dto.SellerRole}

	user := dto.User{
		Login: rand.Text(),
		Name:  rand.Text(),
		Role:  roles[mathRand.Intn(len(roles))],
	}

	for _, override := range overrides {
		override(&user)
	}

	user.Password = user.Hash(password)
	user.APIKeyHash = user.Hash(apiKeyHash)

	err := f.pool.QueryRow(ctx, `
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
		t.Fatalf("create test user: %v", err)
	}

	user.Password = password
	user.APIKeyHash = apiKeyHash

	return &user
}
