package middleware

import (
	"context"
	"net/http"
	"strings"

	"api_buku_nodp/utils"
)

type contextKey string

const (
	ContextUserIDKey   contextKey = "user_id"
	ContextUsernameKey contextKey = "username"
)

func JWTAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.Error(w, http.StatusUnauthorized, "authorization header is required")
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			utils.Error(w, http.StatusUnauthorized, "authorization header format must be: Bearer <token>")
			return
		}

		tokenString := parts[1]

		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			utils.Error(w, http.StatusUnauthorized, "invalid or expired token")
			return
		}

		ctx := context.WithValue(r.Context(), ContextUserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, ContextUsernameKey, claims.Username)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
