package main

import (
	"log"
	"net/http"
	"os"

	"github.com/ko4garM/final-task/internal/api"
	"github.com/ko4garM/final-task/internal/auth"
	"github.com/ko4garM/final-task/internal/db"
)

func main() {
	// Инициализируем конфигурацию
	api.InitConfig()
	config := api.GetConfig()

	// используем конфиг для порта и БД
	port := config.Port
	dbFile := config.DBfile

	// Инициализируем базу данных
	if err := db.Init(dbFile); err != nil {
		log.Printf("Ошибка инициализации БД: %v", err)
		os.Exit(1)
	}

	defer db.Close()

	// Инициализируем API обработчики
	api.Init()

	// Настраиваем файловый сервер с проверкой аутентификации для главной страницы
	webDir := "./web"

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" && auth.IsAuthEnabled() {
			// Проверяем есть ли токен в куках
			cookie, err := r.Cookie("token")
			if err != nil {
				// Нет куки - перенаправление на логин
				http.Redirect(w, r, "/login.html", http.StatusFound)
				return
			}

			// Проверяем валидность токена
			valid, err := auth.ValidateToken(cookie.Value)
			if err != nil || !valid {
				// Невалидный логин - перенаправляем на логин
				http.Redirect(w, r, "/login.html", http.StatusFound)
				return
			}
		}
		// Во всех остальных случаях отдаем статические файлы
		http.FileServer(http.Dir(webDir)).ServeHTTP(w, r)
	})

	// Запускаем сервер
	log.Printf("Сервер запущен на порту %s", port)
	log.Printf("База данных: %s", dbFile)
	if auth.IsAuthEnabled() {
		log.Printf("Аутентификация ВКЛЮЧЕНА")
	} else {
		log.Printf("Аутентификация ОТКЛЮЧЕНА")
	}
	log.Printf("Откройте http://localhost:%s в браузере", port)

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Printf("Ошибка запуска сервера: %v", err)
		os.Exit(1)
	}

}
