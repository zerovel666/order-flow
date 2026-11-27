package repository

import (
	"context"
	"order-flow/internal/db"
	"order-flow/internal/modules/order/infrastructure/dto"

	"github.com/jackc/pgx/v5"
)

type IdempotencyRecordRepository struct {
	*db.TxManager
}

func NewIdempotencyRecordRepository(txManager *db.TxManager) *IdempotencyRecordRepository {
	return &IdempotencyRecordRepository{TxManager: txManager}
}

func (r *IdempotencyRecordRepository) Create(ctx context.Context, dto dto.IdempotencyRecord) error {
	_, err := r.Executor(ctx).Exec(ctx, `
		INSERT INTO idempotency_records(user_id, idempotency_key, request_fingerprint, status)
		VALUES ($1, $2, $3, $4)
	`, dto.UserID, dto.IdempotencyKey, dto.RequestFingerprint, dto.Status)

	return err
}

func (r *IdempotencyRecordRepository) Get(ctx context.Context, idempotencyKey string, fingerprint string) (dto.IdempotencyRecord, error) {
	var dto dto.IdempotencyRecord
	err := r.Executor(ctx).QueryRow(ctx, `
		SELECT
			user_id,
			idempotency_key,
			request_fingerprint,
			status,
			created_at,
			response_body
		FROM idempotency_records
		WHERE idempotency_key = $1
		AND request_fingerprint = $2 
	`, idempotencyKey, fingerprint).Scan(&dto.UserID, &dto.IdempotencyKey, &dto.RequestFingerprint, &dto.Status, &dto.CreatedAt, &dto.ResponseBody)

	return dto, err
}

func (r *IdempotencyRecordRepository) Update(ctx context.Context, data dto.IdempotencyRecord) error {
	tag, err := r.Executor(ctx).Exec(ctx, `
		UPDATE idempotency_records
		SET response_body = $1, status = $2
		WHERE user_id = $3
		AND request_fingerprint = $4
		AND status = $5
	`, data.ResponseBody, dto.COMPLETED, data.UserID, data.RequestFingerprint, dto.PROCESSING)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
