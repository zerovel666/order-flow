package middleware

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"order-flow/internal/config/request"
	"order-flow/internal/config/response"
	"order-flow/internal/config/type_error"
	"order-flow/internal/modules/order/infrastructure/dto"
	"order-flow/internal/modules/order/repository"
	"time"

	"github.com/redis/go-redis/v9"
)

const idemTTL = 60 * time.Hour

func IdempotencyMiddleware(rdb *redis.Client, repo *repository.IdempotencyRecordRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			u, err := request.User(r)
			if err != nil {
				response.UnAuthResponse(w)
				return
			}

			key := r.Header.Get("Idempotency-key")
			if key == "" {
				response.WriteJSON(
					w,
					400,
					response.ErrorResponse(
						"REQUIRED_IDEMPOTENCY_KEY",
						[]response.Message{
							{Lang: "RU", Message: "Требуется ключ идемпотентости"},
							{Lang: "EN", Message: "Idempotency-key is required"},
						},
						nil,
						nil,
					),
				)
				return
			}

			redisKey := fmt.Sprintf("idempotency:create-order:%v:%s", u.ID, key)
			fp, err := fingerprint(r)
			if err != nil {
				response.BadRequest(w, "Навалидное тело запроса")
				return
			}

			record := dto.IdempotencyRecord{
				UserID:             u.ID,
				IdempotencyKey:     redisKey,
				RequestFingerprint: fp,
				Status:             dto.PROCESSING,
			}
			encodeRecord, err := json.Marshal(record)
			if err != nil {
				response.UndefiendError(w, err.Error())
				return
			}

			ok, err := rdb.SetNX(
				r.Context(),
				redisKey,
				encodeRecord,
				idemTTL,
			).Result()
			if err != nil {
				record, err = repo.Get(r.Context(), redisKey, fp)
				if err != nil {
					response.WriteJSON(
						w,
						200,
						response.PgErrResponse(type_error.PgErr(err), err),
					)
					return
				}
				if fp != record.RequestFingerprint {
					response.BadRequest(w, "Is Idempotency-key not valid, use other key")
					return
				}

				if record.Status == dto.PROCESSING {
					response.WriteJSON(
						w,
						409,
						response.ErrorResponse(
							"PROCESSING",
							[]response.Message{
								{Lang: "RU", Message: "Запрос в обработке"},
								{Lang: "EN", Message: "Request is in processing"},
							},
							nil,
							nil,
						),
					)
					return
				}

				var resp response.Response
				if err := json.Unmarshal(record.ResponseBody, &resp); err != nil {
					response.UndefiendError(w, err.Error())
					return
				}
				response.WriteJSON(w, 200, resp)
				return
			}

			if !ok {
				value, err := rdb.Get(r.Context(), redisKey).Bytes()
				if err != nil {
					response.UndefiendError(w, err.Error())
					return
				}

				if err := json.Unmarshal(value, &record); err != nil {
					response.UndefiendError(w, err.Error())
					return
				}

				if fp != record.RequestFingerprint {
					response.BadRequest(w, "Is Idempotency-key not valid, use other key")
					return
				}

				if record.Status == dto.PROCESSING {
					response.WriteJSON(
						w,
						409,
						response.ErrorResponse(
							"PROCESSING",
							[]response.Message{
								{Lang: "RU", Message: "Запрос в обработке"},
								{Lang: "EN", Message: "Request is in processing"},
							},
							nil,
							nil,
						),
					)
					return
				}
				var resp response.Response
				if err := json.Unmarshal(record.ResponseBody, &resp); err != nil {
					response.UndefiendError(w, err.Error())
					return
				}

				response.WriteJSON(w, 200, resp)
				return
			}

			if err = repo.Create(r.Context(), record); err != nil {
				response.WriteJSON(
					w,
					200,
					response.PgErrResponse(type_error.PgErr(err), err),
				)
				return
			}

			next.ServeHTTP(w, r)
			// AFTER HANDLER
			record, err = repo.Get(r.Context(), redisKey, fp)
			if err != nil {
				return
			}

			encodedRecord, err := json.Marshal(record)
			if err != nil {
				log.Printf("marshal idempotency record: %v", err)
				return
			}

			if err := rdb.Set(
				r.Context(),
				redisKey,
				encodedRecord,
				idemTTL,
			).Err(); err != nil {
				log.Printf("cache idempotency record: %v", err)
			}
		})
	}
}

func fingerprint(r *http.Request) (string, error) {
	req, err := request.Parse[[]dto.CreateOrderRequestDTO](r)
	if err != nil {
		return "", err
	}

	payload, err := json.Marshal(req)
	if err != nil {
		return "", err
	}

	r.Body = io.NopCloser(bytes.NewReader(payload))

	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:]), nil
}
