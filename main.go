package main

import (
	"log"
    "13-14-final-project/pkg/db"
    "13-14-final-project/pkg/server"
)

func main() {
    // Инициализируем базу данных
    err := db.Init("scheduler.db")
    if err != nil {
        log.Fatalf("Ошибка инициализации БД: %v", err)
        return
    }
    
    defer db.Close()

    // Запускаем веб-сервер
    server.StartServer()
}
