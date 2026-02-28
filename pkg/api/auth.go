package api

import (
	"encoding/hex"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

// Проверяет JWT из куки.
func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) == 0 {
			next(w, r)
			return
		}

		cookie, err := r.Cookie("token")
		if err != nil || cookie == nil || cookie.Value == "" {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		valid := validateToken(cookie.Value, pass)
		if !valid {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}

// Проверяет JWT.
func validateToken(tokenString, currentPassword string) bool {
	token, err := jwt.ParseWithClaims(tokenString, &pwdClaims{}, func(t *jwt.Token) (interface{}, error) {
		return []byte(currentPassword), nil
	})
	if err != nil || token == nil || !token.Valid {
		return false
	}
	claims, ok := token.Claims.(*pwdClaims)
	if !ok {
		return false
	}
	currentHash := hex.EncodeToString(sha256Hash([]byte(currentPassword)))
	return claims.PwdHash == currentHash
}
