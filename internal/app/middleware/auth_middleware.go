package middleware

import (
	"context"
	"net/http"
	"order-flow/internal/config/request"
	"order-flow/internal/config/response"
	"order-flow/internal/modules/user/infrastructure/dto"
	"order-flow/internal/modules/user/repository"
	"strings"
)

func AuthMiddleware(repo *repository.UserRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			token, _ := strings.CutPrefix(header, "Bearer ")
			if token == "" {
				response.UnAuthResponse(w)
				return
			}

			u := dto.User{}
			u.APIKeyHash = u.Hash(token)
			exists, err := repo.CheckToken(r.Context(), u.APIKeyHash)
			if err != nil || !exists {
				response.UnAuthResponse(w)
				return
			}

			u, err = repo.GetInfoByToken(r.Context(), u)
			if err != nil {
				response.UnAuthResponse(w)
				return
			}

			ctx := context.WithValue(r.Context(), request.UserKey, &u)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
