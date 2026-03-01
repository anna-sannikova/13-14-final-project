package api

import (
    "errors"
    "net/http"
    "strconv"
    "strings"
    "time"
)

const dateFormat = "20060102"

// Функция для проверки, что дата больше текущей
func afterNow(date, now time.Time) bool {
    return date.After(now) || date.Equal(now)
}

// Основная функция расчёта следующей даты
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
    // Проверяем пустые значения
    if repeat == "" || dstart == "" {
        return "", errors.New("пустые параметры")
    }

    // Парсим исходную дату
    date, err := time.Parse(dateFormat, dstart)
    if err != nil {
        return "", err
    }

    // Разбираем правило повторения
    parts := strings.Split(repeat, " ")
    switch parts[0] {
    case "d":
        // Обработка правила d <число>
        if len(parts) != 2 {
            return "", errors.New("неверный формат правила d")
        }
        days, err := strconv.Atoi(parts[1])
        if err != nil || days > 400 || days <= 0 {
            return "", errors.New("неверное количество дней")
        }
        for {
            date = date.AddDate(0, 0, days)
            if afterNow(date, now) {
                break
            }
        }
        return date.Format(dateFormat), nil

    case "y":
        // Обработка ежегодного повторения
        for {
            date = date.AddDate(1, 0, 0)
            if afterNow(date, now) {
                break
            }
        }
        return date.Format(dateFormat), nil

    default:
        return "", errors.New("неподдерживаемый формат правила")
    }
}

// Обработчик API
func nextDateHandler(w http.ResponseWriter, r *http.Request) {
    nowStr := r.FormValue("now")
    dateStr := r.FormValue("date")
    repeat := r.FormValue("repeat")

    var now time.Time
    if nowStr == "" {
        now = time.Now()
    } else {
        var err error
        now, err = time.Parse(dateFormat, nowStr)
        if err != nil {
            http.Error(w, "Неверный формат даты now", http.StatusBadRequest)
            return
        }
    }

    nextDate, err := NextDate(now, dateStr, repeat)
    if err != nil {
        http.Error(w, err.Error(), http.StatusBadRequest)
        return
    }
    
    w.Write([]byte(nextDate))
}


