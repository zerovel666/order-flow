package dto

import (
	"encoding/json"
	"time"
)

type StatusRecord string

const (
	PROCESSING StatusRecord = "processing"
	COMPLETED  StatusRecord = "completed"
)

type IdempotencyRecord struct {
	UserID             int             `json:"user_id"`
	IdempotencyKey     string          `json:"idempotency_key"`
	RequestFingerprint string          `json:"request_fingerprint"`
	ResponseBody       json.RawMessage `json:"response_body"`
	Status             StatusRecord    `json:"status"`
	CreatedAt          time.Time       `json:"created_at"`
}
