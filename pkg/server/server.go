package server

import (
    "log"
    "net/http"
    "os"
    "path/filepath"
	"13-14-final-project/pkg/api"
)

// StartServer запускает веб-сервер
func StartServer() {
    // Определяем порт из переменной окружения или используем значение по умолчанию
    port := "7540"
    if envPort := os.Getenv("TODO_PORT"); envPort != "" {
        port = envPort
    }

    // Получаем абсолютный путь к директории web
    dir, err := filepath.Abs("./web")
    if err != nil {
        log.Fatalf("Ошибка получения пути к директории: %v", err)
    }
    
    // Настраиваем файловый сервер
    http.Handle("/", http.FileServer(http.Dir(dir)))

	 // Инициализация API
    api.Init()  

    // Запускаем сервер
    log.Printf("Запуск сервера на порту %s", port)
    log.Fatal(http.ListenAndServe(":"+port, nil))
}
