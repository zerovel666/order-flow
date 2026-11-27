-- +goose Up
ALTER TABLE idempotency_records ADD COLUMN response_body jsonb;
ALTER TABLE idempotency_records ADD COLUMN status text NOT NULL DEFAULT 'processing' CHECK (status IN ('processing', 'completed'));

-- +goose Down
ALTER TABLE idempotency_records DROP COLUMN response_body;
ALTER TABLE idempotency_records DROP COLUMN status;