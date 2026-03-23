package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

const jwtSecret = "todo-scheduler-secret"

func signinHandler(w http.ResponseWriter, r *http.Request) {
	password := os.Getenv("TODO_PASSWORD")
	if password == "" {
		writeJSON(w, map[string]string{"error": "Аутентификация не требуется"})
		return
	}

	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]string{"error": "ошибка десериализации JSON"})
		return
	}

	if req.Password != password {
		writeJSON(w, map[string]string{"error": "Неверный пароль"})
		return
	}

	hash := sha256.Sum256([]byte(password))
	hashStr := hex.EncodeToString(hash[:])

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"password_hash": hashStr,
	})

	tokenStr, err := token.SignedString([]byte(jwtSecret))
	if err != nil {
		writeJSON(w, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, map[string]string{"token": tokenStr})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		password := os.Getenv("TODO_PASSWORD")
		if password == "" {
			next(w, r)
			return
		}

		var tokenStr string
		cookie, err := r.Cookie("token")
		if err == nil {
			tokenStr = cookie.Value
		}

		if tokenStr == "" {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (any, error) {
			return []byte(jwtSecret), nil
		})
		if err != nil || !token.Valid {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		hash := sha256.Sum256([]byte(password))
		hashStr := hex.EncodeToString(hash[:])

		if claims["password_hash"] != hashStr {
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	}
}
