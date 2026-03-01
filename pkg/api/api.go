

package api

import "net/http"

// Инициализация всех API-обработчиков
func Init() {
    // Регистрация обработчика для /api/nextdate
    http.HandleFunc("/api/nextdate", nextDateHandler)
    
    // Регистрация обработчика для /api/task
    http.HandleFunc("/api/task", taskHandler)
    http.HandleFunc("/api/task/done", taskDoneHandler) // Для /api/task/done
    // Здесь можно добавить другие обработчики
    // Например:
    // http.HandleFunc("/api/another-endpoint", anotherHandler)
}