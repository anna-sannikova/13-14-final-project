//task.go
package db

import (
	"fmt"
	//"log"
	//"os"
	"database/sql"
	"strconv"
	"strings"
	"errors"
    "time"
    "13-14-final-project/pkg/utils"
)


// Структура задачи
type Task struct {
    ID      int64     `db:"id" json:"id"`
    Date    string    `db:"date" json:"date"`
    Title   string    `db:"title" json:"title"`
    Comment string    `db:"comment" json:"comment"`
    Repeat  string    `db:"repeat" json:"repeat"`
}
const dateFormat = "20060102"

// Добавление задачи в БД
func AddTask(task *Task) (int64, error) {
	
	fmt.Printf("Добавление задачи: %+v\n", task)
	//fmt.Printf("Дата не указана, установлена текущая: %s\n", task.Date)
    // Добавляем проверку на пустые поля перед добавлением
    if task.Title == ""{
        return 0, errors.New("Не заполнены обязательные поля")
		fmt.Printf("Не заполнен Заголовок")
    }
    // Если дата не указана, устанавливаем текущую
    //if task.Date == "" {
    //    task.Date = time.Now().Format(dateFormat)
    //    fmt.Printf("Дата не указана, установлена текущая: %s\n", task.Date)
    //}
    
    // Проверяем корректность формата даты
    _, err := time.Parse(dateFormat, task.Date)
    if err != nil {
        return 0, errors.New("Неверный формат даты")
    }
	
    var id int64
    query := `INSERT INTO scheduler (date, title, comment, repeat) 
              VALUES (?, ?, ?, ?)`
    
    res, err := db.Exec(query, 
        task.Date, 
        task.Title, 
        task.Comment, 
        task.Repeat)
    if err != nil {
        return 0, err
    }
    
    id, err = res.LastInsertId()
	fmt.Printf("Задача добавлена с ID: %d", id)
    fmt.Printf("Задача выглядит AddTask: %+v\n", task)
    return id, err
}



// Получение задачи по ID
func GetTask(id string) (*Task, error) {
	fmt.Printf("Функция GetTask запущена")
	fmt.Printf("Задача №%s\n", id)
    if id == "" {
        return nil, errors.New("ID не может быть пустым")
		fmt.Printf("ID не может быть пустым")
    }
    
    taskID, err := strconv.ParseInt(id, 10, 64)
    if err != nil {
        return nil, fmt.Errorf("Неверный формат ID '%s': %w", id, err)
    }

    var task Task
    err = db.QueryRow(`
        SELECT id, date, title, comment, repeat 
        FROM scheduler 
        WHERE id = ?
    `, taskID).Scan(
        &task.ID,
        &task.Date,
        &task.Title,
        &task.Comment,
        &task.Repeat,
    )
    
    if err == sql.ErrNoRows {
        return nil, errors.New("Задача не найдена")
		fmt.Printf("Задача не найдена")
    }
    if err != nil {
		fmt.Printf("Задача №%d\n", task.ID)
        fmt.Printf("Дата: %s\n", task.Date)
        fmt.Printf("Заголовок: %s\n", task.Title)
        fmt.Printf("Комментарий: %s\n", task.Comment)
        fmt.Printf("Повтор: %v\n", task.Repeat)
        return nil, err
    }
    
    // Проверяем, что все поля заполнены
    if task.Title == "" || task.Date == "" {
        return nil, errors.New("Задача содержит пустые обязательные поля")
		fmt.Printf("Задача содержит пустые обязательные поля")
    }
    fmt.Printf("Полученная задача GetTask: %+v", task)
    return &task, nil
}

// Обновление задачи
func UpdateTask(task *Task) error {
	fmt.Printf("Обновление задачи: %+v", task)
    res, err := db.Exec(`
        UPDATE scheduler 
        SET date = ?, title = ?, comment = ?, repeat = ?
        WHERE id = ?
    `, 
        task.Date, 
        task.Title, 
        task.Comment, 
        task.Repeat, 
        task.ID)
    
    if err != nil {
        return err
    }
    
    count, err := res.RowsAffected()
    if err != nil {
        return err
    }
    if count == 0 {
        return fmt.Errorf("задача с ID %d не найдена", task.ID)
    }
    
    // Проверяем, что задача существует после обновления
    var checkTask Task
    err = db.QueryRow(`
        SELECT id, date, title, comment, repeat 
        FROM scheduler 
        WHERE id = ?
    `, task.ID).Scan(
        &checkTask.ID,
        &checkTask.Date,
        &checkTask.Title,
        &checkTask.Comment,
        &checkTask.Repeat,
    )
    
    if err == sql.ErrNoRows {
        return errors.New("задача не найдена после обновления")
    }
    
    // Проверяем, что все поля сохранились корректно
    if checkTask.Title != task.Title || 
       checkTask.Date != task.Date || 
       checkTask.Comment != task.Comment || 
       checkTask.Repeat != task.Repeat {
        return errors.New("некорректное обновление задачи")
    }
    fmt.Printf("Задача обновлена успешно")
    return nil
}

func CheckDate(task *Task) error {
    now := time.Now().UTC()
    
    fmt.Printf("--- Начало проверки задачи ---\n")
    fmt.Printf("Исходная задача: %+v\n", task)
    fmt.Printf("Текущая дата (UTC): %s\n", now.Format("2006-01-02 15:04:05"))
    
    //originalDate := task.Date
    
    if task.Title == "" {
        return errors.New("Не указан заголовок задачи")
    }
    
    if task.Date == "" {
        fmt.Printf("Дата пустая, устанавливаем текущую: %s\n", now.Format("20060102"))
        task.Date = now.Format("20060102")
    }
    
    // Парсим дату один раз
    t, err := time.Parse("20060102", task.Date)
    if err != nil {
        return errors.New("Неверный формат даты")
    }
    t = t.UTC()
    fmt.Printf("Разобранная дата (UTC): %s\n", t.Format("2006-01-02 15:04:05"))
    
    if task.Repeat != "" {
        fmt.Printf("Проверяем правило повторения: %s\n", task.Repeat)
        parts := strings.Split(task.Repeat, " ")
        switch parts[0] {
        case "d", "y":
            fmt.Printf("Допустимый тип повторения\n")
        default:
            return errors.New("Неподдерживаемый тип повторения")
        }
    }
    
    // Проверка на дату в прошлом с учетом повторений
    //if t.Truncate(24 * time.Hour).Before(now.Truncate(24 * time.Hour)) {
        // Разрешаем даты в прошлом только для задач с повторением
    //    if task.Repeat == "" {
    //        fmt.Printf("Ошибка проверки даты: Дата не может быть меньше сегодняшней CheckDate\n")
    //        return errors.New("Ошибка проверки даты: Дата не может быть меньше сегодняшней")
    //    }
   // }

      // Проверка на дату в прошлом с учетом повторений
    if t.Truncate(24 * time.Hour).Before(now.Truncate(24 * time.Hour)) {
        // Для задач с повторением вычисляем следующую дату
        if task.Repeat != "" {
            next, err := utils.NextDate(time.Now(), task.Date, task.Repeat)
            if err == nil {
                nextTime, _ := time.Parse("20060102", next)
                if !nextTime.Before(now) {
                    // Если следующая дата в будущем - считаем задачу валидной
                    return nil
                }
                if nextTime.Before(now) {
                    task.Date = now.Format("20060102")
                    fmt.Printf("Установлена текущая дата, так как будущая тоже меньше сегодняшней CheckDate: %s\n", task.Date)
                }
            }
        }
        fmt.Printf("Ошибка проверки даты: Дата не может быть меньше сегодняшней CheckDate\n")
        //return errors.New("Дата не может быть меньше сегодняшней")
        if task.Repeat == "" {
          task.Date = now.Format("20060102")
                    fmt.Printf("Установлена текущая дата, так как правила нет и дата меньше сегодняшней CheckDate: %s\n", task.Date)
        }
    }
    
    if task.Repeat != "" {
        next, err := utils.NextDate(time.Now(), task.Date, task.Repeat)
        if err != nil {
            return errors.New("Неверное правило повторения")
        }
        
        _, err = time.Parse("20060102", next)
        if err != nil {
            return errors.New("Ошибка вычисления следующей даты")
        }
        
        // Проверяем, что следующая дата не в прошлом
        //nextTime, _ := time.Parse("20060102", next)
        //if nextTime.Before(now) {
        //    fmt.Printf("Следующая дата повторения не может быть в прошлом CheckDate \n")
        //    return errors.New("Следующая дата повторения не может быть в прошлом")
        //}
    }
    
    fmt.Printf("--- Конец проверки задачи ---\n")
    return nil
}






func Tasks(limit int) ([]*Task, error) {
    rows, err := db.Query(`
        SELECT id, date, title, comment, repeat 
        FROM scheduler 
        ORDER BY date ASC 
        LIMIT ?
    `, limit)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var tasks []*Task
    for rows.Next() {
        task := &Task{}
        err := rows.Scan(
            &task.ID,
            &task.Date,
            &task.Title,
            &task.Comment,
            &task.Repeat,
        )
        if err != nil {
            return nil, err
        }
        tasks = append(tasks, task)
    }
    
    // Возвращаем пустой срез вместо nil
    if tasks == nil {
        return []*Task{}, nil
    }
    return tasks, nil
}
// Удаление задачи по ID
func DeleteTask(id string) error {
    taskID, err := strconv.ParseInt(id, 10, 64)
    if err != nil {
        return fmt.Errorf("Неверный формат ID '%s': %w", id, err)
    }
    
    res, err := db.Exec("DELETE FROM scheduler WHERE id = ?", taskID)
    if err != nil {
        return err
    }
    
    count, _ := res.RowsAffected()
    if count == 0 {
        return fmt.Errorf("задача с ID %d не найдена", taskID)
    }
    return nil
}

// Обновление даты задачи
func UpdateDate(next string, id string) error {
    fmt.Printf("Обновление даты для задачи ID=%s\n", id)
    
    // Проверяем корректность ID
    _, err := strconv.ParseInt(id, 10, 64)
    if err != nil {
        fmt.Printf("Ошибка преобразования ID: %v\n", err)
        return fmt.Errorf("Неверный формат ID '%s': %w", id, err)
    }
    
    // Проверяем корректность формата даты
    _, err = time.Parse(dateFormat, next)
    if err != nil {
        fmt.Printf("Ошибка формата новой даты: %v\n", err)
        return fmt.Errorf("Неверный формат даты: %w", err)
    }
    
    // Выполняем обновление в базе данных
    result, err := db.Exec(
        "UPDATE scheduler SET date = ? WHERE id = ?",
        next,
        id,
    )
    if err != nil {
        fmt.Printf("Ошибка при обновлении даты: %v\n", err)
        return fmt.Errorf("Ошибка обновления даты: %w", err)
    }
    
    // Получаем количество обновленных строк
    rowsAffected, _ := result.RowsAffected()
    fmt.Printf("Строк обновлено функция UpdateDate: %d\n", rowsAffected)
    
    fmt.Printf("Дата успешно обновлена для задачи ID=%s\n", id)
    fmt.Printf("Обновление даты функция UpdateDate =%s\n", next)
    
    return nil
}
