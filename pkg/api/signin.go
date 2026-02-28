package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Тело запроса входа.
type signinRequest struct {
	Password string `json:"password"`
}

// Полезная нагрузка JWT.
type pwdClaims struct {
	PwdHash string `json:"pwd"`
	jwt.RegisteredClaims
}

const tokenExpireHours = 8

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var body signinRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeJSON(w, map[string]string{"error": "Неверный запрос"}, http.StatusBadRequest)
		return
	}

	envPass := os.Getenv("TODO_PASSWORD")
	if envPass == "" {
		writeJSON(w, map[string]string{"error": "Аутентификация не настроена"}, http.StatusBadRequest)
		return
	}

	if body.Password != envPass {
		writeJSON(w, map[string]string{"error": "Неверный пароль"}, http.StatusBadRequest)
		return
	}

	pwdHash := hex.EncodeToString(sha256Hash([]byte(envPass)))
	claims := pwdClaims{
		PwdHash: pwdHash,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(tokenExpireHours * time.Hour)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(envPass))
	if err != nil {
		writeJSON(w, map[string]string{"error": "Ошибка создания токена"}, http.StatusInternalServerError)
		return
	}

	writeJSON(w, map[string]string{"token": signed}, http.StatusOK)
}

func sha256Hash(b []byte) []byte {
	h := sha256.Sum256(b)
	return h[:]
}
