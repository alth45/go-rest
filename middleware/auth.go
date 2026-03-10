package middleware

import (
	"context"
	"net/http"
	"os"
	"strings"

	"book-api/pkg/utils"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserIDKey contextKey = "userID"
const EmailKey contextKey = "email"

func Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Ambil token dari header
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			utils.WriteSuccess(w, http.StatusUnauthorized, map[string]string{"error": "missing authorization header"})
			return
		}

		// Format harus "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.WriteSuccess(w, http.StatusUnauthorized, map[string]string{"error": "invalid authorization format"})
			return
		}

		tokenStr := parts[1]

		// Parse & verify token
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "dev-secret-change-in-production"
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
			// Pastikan signing method-nya HS256 — jangan skip ini!
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(secret), nil
		})

		if err != nil || !token.Valid {
			utils.WriteError(w, http.ErrBodyReadAfterClose)
			return
		}

		// Inject user info ke context
		claims := token.Claims.(jwt.MapClaims)
		ctx := context.WithValue(r.Context(), UserIDKey, claims["sub"])
		ctx = context.WithValue(ctx, EmailKey, claims["email"])

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
