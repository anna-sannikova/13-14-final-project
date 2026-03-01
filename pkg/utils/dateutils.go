package utils

import (
    "errors"
    "strconv"
    "strings"
    "time"
    "fmt"
)

const dateFormat = "20060102"

// Функция для проверки, что дата больше текущей
//func AfterNow(date, now time.Time) bool {
//    return date.After(now) || date.Equal(now)
//}
func AfterNow(t time.Time, now time.Time) bool {
    return t.After(now)
}

// Основная функция расчёта следующей даты
//func NextDate(now time.Time, dstart string, repeat string) (string, error) {
    // Обработка "today"
//    if dstart == "today" {
//        dstart = now.Format(dateFormat)
//    }

    // Проверяем пустые значения
//    if repeat == "" || dstart == "" {
//        return "", errors.New("пустые параметры")
//    }

    // Парсим исходную дату
//    date, err := time.Parse(dateFormat, dstart)
//    if err != nil {
//        return "", err
//    }

    // Разбираем правило повторения
//    parts := strings.Split(repeat, " ")
//    switch parts[0] {
//    case "d":
        // Обработка правила d <число>
//        if len(parts) != 2 {
//            return "", errors.New("неверный формат правила d")
//        }
//        days, err := strconv.Atoi(parts[1])
//        if err != nil || days > 400 || days <= 0 {
//            return "", errors.New("неверное количество дней")
//        }
//        for {
//            date = date.AddDate(0, 0, days)
//            if AfterNow(date, now) {
//                break
//            }
//        }
//        return date.Format(dateFormat), nil

//    case "y":
        // Обработка ежегодного повторения
//        for {
//            date = date.AddDate(1, 0, 0)
//            if AfterNow(date, now) {
//                break
//            }
//        }
//        return date.Format(dateFormat), nil

//    default:
//        return "", errors.New("неподдерживаемый формат правила")
//    }
//}
func NextDate(now time.Time, dstart string, repeat string) (string, error) {
    // Парсим исходную дату
    date, err := time.Parse(dateFormat, dstart)
    if err != nil {
        return "", err
    }
    fmt.Printf("Исходная дата в NextDate: %s\n", date)
    
    // Разбираем правило повторения
    parts := strings.Split(repeat, " ")
    fmt.Printf("Правило повторения в NextDate: %v\n", parts)
    
    // Определяем тип интервала
    interval := parts[0]
    var days int // Объявляем days вне условного блока
    
    // Проверка формата только для типов, кроме y
    if interval != "y" {
        if len(parts) != 2 {
            return "", errors.New("некорректный формат повторения")
        }
        
        // Парсим количество дней
        daysStr := parts[1]
        var err error
        days, err = strconv.Atoi(daysStr)
        if err != nil {
            return "", errors.New("некорректное количество дней")
        }
    }
    
    // Расчет следующей даты
    switch interval {
    case "d":
        lastDate := date
        // Всегда добавляем период, независимо от текущей даты
        lastDate = lastDate.AddDate(0, 0, days)
        fmt.Printf("Следующая дата в NextDate: %s\n", lastDate)
        return lastDate.Format(dateFormat), nil
        
    case "y":
        // Для ежегодного повторения просто добавляем год
        fmt.Printf("Следующая дата при повторении год в NextDate: %s\n", date.AddDate(1, 0, 0).Format(dateFormat))
        return date.AddDate(1, 0, 0).Format(dateFormat), nil
        
    default:
        fmt.Printf("неизвестный тип интервала повторения в NextDate")
        return "", errors.New("неизвестный тип интервала повторения")
    }
}


