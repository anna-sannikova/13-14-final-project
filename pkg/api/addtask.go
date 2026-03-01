//addtask.go
package api

import (
    "encoding/json"
    "net/http"
    "strings"
	"strconv"
	"fmt"
	"io"
	"bytes"
    "13-14-final-project/pkg/db"
	"time"
    "13-14-final-project/pkg/utils"
)

// Функция для записи JSON-ответа
//func writeJson(w http.ResponseWriter, data any) {
//    w.Header().Set("Content-Type", "application/json; charset=UTF-8")
//    json.NewEncoder(w).Encode(data)
//}
func writeJson(w http.ResponseWriter, data any) {
    w.Header().Set("Content-Type", "application/json; charset=UTF-8")
    if err := json.NewEncoder(w).Encode(data); err != nil {
        http.Error(w, "Ошибка кодирования JSON", http.StatusInternalServerError)
    }
}
func addTaskHandler(w http.ResponseWriter, r *http.Request) {
    var task db.Task
    
    // Десериализация JSON
    err := json.NewDecoder(r.Body).Decode(&task)
    defer r.Body.Close()
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"})
        return
    }
        
    
    // Проверка обязательных полей
    if task.Title == "" {
        writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
        return
    }
    
    // Сохраняем исходную дату для проверки
   // originalDate := task.Date
    
    // Проверка даты
    err = db.CheckDate(&task)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка проверки даты: " + err.Error()})
        return
    }
    
    // Если дата изменилась, проверяем, была ли она пустой или "today"
   // if originalDate != "" && originalDate != "today" && originalDate != task.Date {
    //    writeJson(w, map[string]string{"error": "Дата должна оставаться неизменной"})
       // return
   // }
    //if originalDate != "" && originalDate != task.Date {
    //    writeJson(w, map[string]string{"error": "Дата должна оставаться неизменной"})
    //    return
    //}
    
    // Проверка правил повторения
    validRepeats := map[string]bool{
        "d": true,
        "y": true,
    }
    
    if task.Repeat != "" {
        parts := strings.Split(task.Repeat, " ")
        if len(parts) > 0 {
            if !validRepeats[parts[0]] {
                writeJson(w, map[string]string{"error": "Недопустимое правило повторения"})
                return
            }
        }
    }
    
    // Добавление в БД
    id, err := db.AddTask(&task)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка добавления задачи: " + err.Error()})
        return
    }
    
    // Успешный ответ
    writeJson(w, map[string]any{
        "id": id,
        "message": "Задача успешно добавлена",
        "task": task,
    })
}

// Основной обработчик /api/task
func taskHandler(w http.ResponseWriter, r *http.Request) {
	var task db.Task
    switch r.Method {
    case http.MethodPost:
        addTaskHandler(w, r)
        
    case http.MethodGet:
		fmt.Printf("Выбран метод GET")
        id := r.URL.Query().Get("id")
        if id == "" {
            writeJson(w, map[string]string{"error": "Не указан идентификатор"})
			fmt.Printf("Не указан идентификатор")
            return
        }
        
        task, err := db.GetTask(id)
        if err != nil {
            writeJson(w, map[string]string{"error": err.Error()})
            return
        }
        
        writeJson(w, map[string]any{
            "id": strconv.FormatInt(task.ID, 10),
            "date":    task.Date,
            "title":   task.Title,
            "comment": task.Comment,
            "repeat":  task.Repeat,
        })
        
    case http.MethodPut:
    fmt.Printf("Выбран метод PUT")
    
    // Читаем тело запроса
    body, err := io.ReadAll(r.Body)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка чтения тела запроса: " + err.Error()})
        return
    }
    defer r.Body.Close()
    
    // Создаем временную структуру для десериализации
    type tempTask struct {
        ID      string    `json:"id"`
        Date    string    `json:"date"`
        Title   string    `json:"title"`
        Comment string    `json:"comment"`
        Repeat  string    `json:"repeat"`
	}
    
    var temp tempTask
    err = json.NewDecoder(bytes.NewBuffer(body)).Decode(&temp)
    if err != nil {
        fmt.Printf("Ошибка десериализации JSON: %v\n", err)
        fmt.Printf("Невалидный JSON: %s\n", string(body))
        writeJson(w, map[string]string{"error": "Ошибка десериализации JSON: " + err.Error()})
        return
    }

	fmt.Printf("Десериализованные данные: %+v\n", temp) 

    // Проверяем, что ID присутствует и не пустой
    if temp.ID == "" {
        writeJson(w, map[string]string{"error": "ID не может быть пустым"})
        return
    }
    
    // Преобразуем ID в int64
    id, err := strconv.ParseInt(temp.ID, 10, 64)
    if err != nil {
        fmt.Printf("Ошибка преобразования ID: %v\n", err)
        writeJson(w, map[string]string{"error": "Неверный формат ID: " + err.Error()})
        return
    }
    
	    // Создаем объект db.Task с правильным типом ID
    //task := db.Task{
    //    ID:      id,
    //    Date:    temp.Date,
    //    Title:   temp.Title,
    //    Comment: temp.Comment,
    //    Repeat:  temp.Repeat,
    //}

	fmt.Printf("Получившийся id: %+v\n", id)
    task.ID = id
	task.Date = temp.Date
    task.Title = temp.Title
    task.Comment = temp.Comment
    task.Repeat = temp.Repeat

	fmt.Printf("Получившийся task.ID: %+v\n", task.ID)
    // Проверка на положительный ID
    if task.ID <= 0 {
        writeJson(w, map[string]string{"error": "ID должен быть положительным числом"})
        return
    }

    fmt.Printf("Полученная задача для обновления: %+v\n", task)
    
    // Проверяем существование задачи перед обновлением
    _, err = db.GetTask(temp.ID)
    if err != nil {
        writeJson(w, map[string]string{"error": "Задача не найдена для обновления"})
		fmt.Printf("Задача не найдена для обновления")
        return
    }

        if task.ID == 0 {
            writeJson(w, map[string]string{"error": "Не указан идентификатор задачи"})
            return
        }
        
        // Проверка обязательных полей
        if task.Title == "" {
            writeJson(w, map[string]string{"error": "Не указан заголовок задачи"})
            return
        }
        
        // Проверка даты
        err = db.CheckDate(&task)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка проверки даты: " + err.Error()})
            return
        }
        
        // Проверка правил повторения
        validRepeats := map[string]bool{
            "d": true,
            "y": true,
        }
        
        if task.Repeat != "" {
            parts := strings.Split(task.Repeat, " ")
            if len(parts) > 0 {
                if !validRepeats[parts[0]] {
                    writeJson(w, map[string]string{"error": "Недопустимое правило повторения"})
                    return
                }
            }
        }
        
        err = db.UpdateTask(&task)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка обновления задачи: " + err.Error()})
            return
        }
        
        writeJson(w, map[string]any{})
    
	case http.MethodDelete:
    fmt.Printf("Выбран метод DELETE")
    
    id := r.URL.Query().Get("id")
    if id == "" {
        writeJson(w, map[string]string{"error": "Не указан идентификатор задачи"})
        return
    }
    
    err := db.DeleteTask(id)
    if err != nil {
        writeJson(w, map[string]string{"error": err.Error()})
        return
    }
    
        writeJson(w, map[string]any{})	

    default:
    writeJson(w, map[string]any{
        "error": "Метод не поддерживается",
        "allowed_methods": []string{"POST", "GET", "PUT"},
    })
 }
}

func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
    id := r.URL.Query().Get("id")
    if id == "" {
        http.Error(w, "ID не указан", http.StatusBadRequest)
        fmt.Printf("ID не указан taskDoneHandler")
		return

    }
    
    task, err := db.GetTask(id)
    if err != nil {
        http.Error(w, "Задача не найдена", http.StatusNotFound)
		fmt.Printf("Задача не найдена taskDoneHandler")
        return
    }
    
    var response = make(map[string]interface{})
    
    if task.Repeat == "" {
        // Для одноразовой задачи - удаляем
        err = db.DeleteTask(id)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка при удалении задачи: " + err.Error()})
			fmt.Printf("Ошибка при удалении задачи taskDoneHandler")
            return
        }
    } else {
        // Для периодической задачи - обновляем дату
        nextDate, err := utils.NextDate(time.Now(), task.Date, task.Repeat)
		fmt.Printf("Передана дата NextDate из taskDoneHandler текущая : %s\n", task.Date)
		fmt.Printf("Передана дата time.Now из taskDoneHandler : %s\n", time.Now())
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка расчета следующей даты: " + err.Error()})
            fmt.Printf("Ошибка расчета следующей даты taskDoneHandler")
			return
        }
        fmt.Printf("Новая дата taskDoneHandler: %s\n", nextDate)
        err = db.UpdateDate(nextDate, id)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка обновления даты: " + err.Error()})
            fmt.Printf("Ошибка обновления датыtaskDoneHandler")
			return
        }
		 // Проверяем, что дата обновилась
        updatedTask, err := db.GetTask(id)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка получения обновленной задачи: " + err.Error()})
            return
        }
        fmt.Printf("Полученная задача из БД после обновления даты taskDoneHandler: %+v\n", task)
        fmt.Printf("Дата после обновления в БД taskDoneHandler: %s\n", updatedTask.Date)
        
        if updatedTask.Date != nextDate {
            writeJson(w, map[string]string{"error": "Дата не обновилась в базе данных"})
            return
        }
		// Обновляем дату в объекте задачи
        task.Date = nextDate
		fmt.Printf("Обновленная дата в объекте задачи task.Date = nextDate в taskDoneHandler : %s\n", task.Date)
    }
    
    // Возвращаем пустой JSON
    writeJson(w, response)
}