package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/ko4garM/final-task/internal/auth"
)

// SingInRequest структура для запроса входа
type SingInRequest struct {
	Password string `json:"password"`
}

// SingInResponse структура для ответа входа
type SingInResponse struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

// SingInHandler обработчик для аутентификации
func SingInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, SingInResponse{Error: "Метод не поддерживается"}, http.StatusMethodNotAllowed)
		return
	}

	var req SingInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, SingInResponse{Error: fmt.Sprintf("Ошибка декодирования JSON: %v", err)}, http.StatusBadRequest)
		return
	}

	// Проверяем пароль
	envPassword := GetConfig().Password
	if envPassword == "" {
		writeJSON(w, SingInResponse{Error: "Аутентификация не настроена"}, http.StatusInternalServerError)
		return
	}

	if req.Password != envPassword {
		writeJSON(w, SingInResponse{Error: "Неверный пароль"}, http.StatusUnauthorized)
		return
	}

	// Генерируем токен
	token, err := auth.GenerateToken()
	if err != nil {
		writeJSON(w, SingInResponse{Error: fmt.Sprintf("Ошибка генерации токена: %v", err)}, http.StatusInternalServerError)
		return
	}

	// Устанавливаем куку
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Expires:  time.Now().Add(8 * time.Hour),
		HttpOnly: true,
		Path:     "/",
		SameSite: http.SameSiteLaxMode,
	})

	writeJSON(w, SingInResponse{Token: token}, http.StatusOK)
}

// AuthMiddleware middleware для проверки аутентификации
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		config := GetConfig()
		fmt.Printf("AuthMiddleware: Password='%s', Path=%s\n", config.Password, r.URL.Path)

		// Если аутентификация отключена, пропускаем
		if !auth.IsAuthEnabled() {
			fmt.Printf("AuthMiddleware: Аутентификация ОТКЛЮЧЕНА - пропускаем\n")
			next(w, r)
			return
		}

		fmt.Printf("AuthMiddleware: Аутентификация ВКЛЮЧЕНА - проверяем токен\n")

		// Для API запросов проверяем токен
		if strings.HasPrefix(r.URL.Path, "/api/") {
			// Получаем токен из куки
			var token string
			cookie, err := r.Cookie("token")
			if err == nil {
				token = cookie.Value
			}

			// Если куки нет, пробуем получить токен из заголовка Authorization
			if token == "" {
				authHeader := r.Header.Get("Authorization")
				if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
					token = authHeader[7:]
				}
			}

			valid, err := auth.ValidateToken(token)
			if err != nil || !valid {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				json.NewEncoder(w).Encode(map[string]string{
					"error": "Authentication required",
				})
				return
			}
			next(w, r)
			return
		}

		// Для веб-страниц проверяем только корневой путь "/"
		if r.URL.Path == "/" {
			// Проверяем наличие токена в куках
			cookie, err := r.Cookie("token")
			if err != nil {
				// Нет куки - перенаправление на логин
				http.Redirect(w, r, "/login.html", http.StatusFound)
				return
			}

			// Проверяем валидность токена
			valid, err := auth.ValidateToken(cookie.Value)
			if err != nil || !valid {
				// Невалидный токен - перенаправляем на логин
				http.Redirect(w, r, "/login.html", http.StatusFound)
				return
			}
		}

		next(w, r)
	})
}

// Вспомогательная функция для получения пароля из env
func getEnvPassword() string {
	return os.Getenv("TODO_PASSWORD")
}
