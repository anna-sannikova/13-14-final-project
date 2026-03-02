package db

import (
    "database/sql"
	"fmt"
    "log"
    "os"
    "path/filepath"
    _ "modernc.org/sqlite"
)

// Глобальная переменная для хранения подключения к БД
var db *sql.DB

// SQL-схема для создания таблицы scheduler
const schema = `
CREATE TABLE scheduler (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date CHAR(8) NOT NULL,
    title VARCHAR(255) NOT NULL,
    comment TEXT,
    repeat VARCHAR(128)
);
CREATE INDEX idx_date ON scheduler(date);
`

// Функция инициализации базы данных
func Init(dbFile string) error {
    // Формируем абсолютный путь к файлу БД
    absPath, err := filepath.Abs(dbFile)
    if err != nil {
        return fmt.Errorf("ошибка получения пути к БД: %w", err)
    }

    // Проверяем существование файла БД
    _, err = os.Stat(absPath)
    var install bool
    if err != nil {
        install = true
    }

    // Открываем подключение к БД
    var errOpen error
    db, errOpen = sql.Open("sqlite", absPath)
    if errOpen != nil {
        return errOpen
    }
    defer func() {
        if err != nil {
            db.Close()
        }
    }()

    // Проверяем подключение
    if err := db.Ping(); err != nil {
        return err
    }

    // Если файл не существовал, создаем таблицу
    if install {
        _, err := db.Exec(schema)
        if err != nil {
            return err
        }
    }

    log.Printf("База данных успешно инициализирована: %s", absPath)
    return nil
}

// Функция закрытия подключения к БД
func Close() {
    if db != nil {
        db.Close()
    }
}

// Добавим функцию для получения подключения
func GetDB() *sql.DB {
    return db
}
