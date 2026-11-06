package repository

import (
	"context"
	"order-flow/internal/db"
	"order-flow/internal/modules/user/infrastructure/dto"
)

type UserRepository struct {
	*db.TxManager
}

func NewUserRepository(txManager *db.TxManager) *UserRepository {
	return &UserRepository{TxManager: txManager}
}

func (r *UserRepository) Create(ctx context.Context, u dto.User) (dto.User, error) {
	err := r.Executor(ctx).QueryRow(
		ctx,
		`INSERT INTO users (name, login, password, role, api_key_hash)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at, updated_at`,
		u.Name, u.Login, u.Password, u.Role, u.APIKeyHash,
	).Scan(&u.ID, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return dto.User{}, err
	}

	return u, nil
}

func (r *UserRepository) Verify(ctx context.Context, u dto.User) (bool, error) {
	result, err := r.Executor(ctx).Exec(
		ctx,
		`UPDATE users
		 SET api_key_hash = $1,
		     updated_at = NOW()
		 WHERE login = $2
		   AND password = $3`,
		u.APIKeyHash,
		u.Login,
		u.Password,
	)
	if err != nil {
		return false, err
	}

	return result.RowsAffected() > 0, nil
}

func (r *UserRepository) CheckToken(ctx context.Context, token string) (bool, error) {
	var exists bool

	err := r.Executor(ctx).QueryRow(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM users WHERE api_key_hash = $1)`,
		token,
	).Scan(&exists)

	return exists, err
}

func (r *UserRepository) GetInfoByToken(ctx context.Context, u dto.User) (dto.User, error) {
	err := r.Executor(ctx).QueryRow(
		ctx,
		`SELECT id, name, login, role, created_at, updated_at
		 FROM users WHERE api_key_hash = $1
		`,
		u.APIKeyHash,
	).Scan(&u.ID, &u.Name, &u.Login, &u.Role, &u.CreatedAt, &u.UpdatedAt)

	if err != nil {
		return u, err
	}

	return u, nil
}
