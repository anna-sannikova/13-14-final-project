package api

import (
    "encoding/json"
    "net/http"
    "strings"
    "strconv"
    "fmt"
    "log"
    "io"
    "bytes"
    "13-14-final-project/pkg/db"
    "time"
    "13-14-final-project/pkg/utils"
)

// Функция для записи JSON-ответа с указанием статуса
func writeJson(w http.ResponseWriter, data any, statusCode int) {
    w.Header().Set("Content-Type", "application/json; charset=UTF-8")

	if statusCode == http.StatusNoContent {
        // Отправляем пустой JSON-объект
        empty := map[string]any{}
        err := json.NewEncoder(w).Encode(empty)
        if err != nil {
            http.Error(w, "Ошибка при кодировании JSON", http.StatusInternalServerError)
            return
        }
        w.WriteHeader(statusCode)
        return
    }

    w.WriteHeader(statusCode)
    
    err := json.NewEncoder(w).Encode(data)
    if err != nil {
        log.Printf("Ошибка кодирования JSON: %v", err)
        http.Error(w, "Ошибка при кодировании JSON", http.StatusInternalServerError)
    }
}

func addTaskHandler(w http.ResponseWriter, r *http.Request) {
    var task db.Task
    
    // Десериализация JSON
    err := json.NewDecoder(r.Body).Decode(&task)
    defer r.Body.Close()
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка десериализации JSON"}, http.StatusBadRequest)
        return
    }
    
    // Проверка обязательных полей
    if task.Title == "" {
        writeJson(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
        return
    }
    
    // Проверка даты
    err = db.CheckDate(&task)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка проверки даты: " + err.Error()}, http.StatusBadRequest)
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
                writeJson(w, map[string]string{"error": "Недопустимое правило повторения"}, http.StatusBadRequest)
                return
            }
        }
    }
    
    // Добавление в БД
    id, err := db.AddTask(&task)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка добавления задачи: " + err.Error()}, http.StatusInternalServerError)
        return
    }
    
    // Успешный ответ
    writeJson(w, map[string]any{
        "id": id,
        "message": "Задача успешно добавлена",
        "task": task,
    }, http.StatusOK)
}

// Основной обработчик /api/task
func taskHandler(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodPost:
        handlePostTask(w, r)
    case http.MethodGet:
        handleGetTask(w, r)
    case http.MethodPut:
        handlePutTask(w, r)
    case http.MethodDelete:
        handleDeleteTask(w, r)
    default:
        writeJson(w, map[string]any{
            "error": "Метод не поддерживается",
            "allowed_methods": []string{"POST", "GET", "PUT", "DELETE"},
        }, http.StatusMethodNotAllowed)
    }
}

// Обработка POST запроса
func handlePostTask(w http.ResponseWriter, r *http.Request) {
    addTaskHandler(w, r)
}

// Обработка GET запроса
func handleGetTask(w http.ResponseWriter, r *http.Request) {
    fmt.Printf("Выбран метод GET")
    id := r.URL.Query().Get("id")
    if id == "" {
        writeJson(w, map[string]string{"error": "Не указан идентификатор"}, http.StatusBadRequest)
        return
    }

    task, err := db.GetTask(id)
    if err != nil {
        writeJson(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
        return
    }

    writeJson(w, map[string]any{
        "id": strconv.FormatInt(task.ID, 10),
        "date": task.Date,
        "title": task.Title,
        "comment": task.Comment,
        "repeat": task.Repeat,
    }, http.StatusOK)
}

// Обработка PUT запроса
func handlePutTask(w http.ResponseWriter, r *http.Request) {
    fmt.Printf("Выбран метод PUT")
    
    // Читаем тело запроса
    body, err := io.ReadAll(r.Body)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка чтения тела запроса: " + err.Error()}, http.StatusBadRequest)
        return
    }
    defer r.Body.Close()
    
    // Создаем временную структуру для десериализации
    type tempTask struct {
        ID string `json:"id"`
        Date string `json:"date"`
        Title string `json:"title"`
        Comment string `json:"comment"`
        Repeat string `json:"repeat"`
    }
    
    var temp tempTask
    var task db.Task
    err = json.NewDecoder(bytes.NewBuffer(body)).Decode(&temp)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка десериализации JSON: " + err.Error()}, http.StatusBadRequest)
        return
    }

    // Проверяем, что ID присутствует и не пустой
    if temp.ID == "" {
        writeJson(w, map[string]string{"error": "ID не может быть пустым"}, http.StatusBadRequest)
        return
    }
    
    // Преобразуем ID в int64
    id, err := strconv.ParseInt(temp.ID, 10, 64)
    if err != nil {
        writeJson(w, map[string]string{"error": "Неверный формат ID: " + err.Error()}, http.StatusBadRequest)
        return
    }
    
    task.ID = id
    task.Date = temp.Date
    task.Title = temp.Title
    task.Comment = temp.Comment
    task.Repeat = temp.Repeat

    // Проверка на положительный ID
    if task.ID <= 0 {
        writeJson(w, map[string]string{"error": "ID должен быть положительным числом"}, http.StatusBadRequest)
        return
    }

    // Проверяем существование задачи перед обновлением
    _, err = db.GetTask(temp.ID)
    if err != nil {
        writeJson(w, map[string]string{"error": "Задача не найдена для обновления"}, http.StatusNotFound)
        return
    }

    // Проверка обязательных полей
    if task.Title == "" {
        writeJson(w, map[string]string{"error": "Не указан заголовок задачи"}, http.StatusBadRequest)
        return
    }
    
    // Проверка даты
    err = db.CheckDate(&task)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка проверки даты: " + err.Error()}, http.StatusBadRequest)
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
                            writeJson(w, map[string]string{"error": "Недопустимое правило повторения"}, http.StatusBadRequest)
                            return
                        }
                    }
                }
                
    // Обновление задачи в БД
    err = db.UpdateTask(&task)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка обновления задачи: " + err.Error()}, http.StatusInternalServerError)
        return
    }
                
    writeJson(w, map[string]any{"message": "Задача успешно обновлена"}, http.StatusOK)
}
            
// Обработка DELETE запроса
func handleDeleteTask(w http.ResponseWriter, r *http.Request) {
    fmt.Printf("Выбран метод DELETE")
                
    id := r.URL.Query().Get("id")
    if id == "" {
        writeJson(w, map[string]string{"error": "Не указан идентификатор задачи"}, http.StatusBadRequest)
        return
    }
                
    err := db.DeleteTask(id)
    if err != nil {
        writeJson(w, map[string]string{"error": err.Error()}, http.StatusNotFound)
        return
    }
                
    writeJson(w, map[string]any{"message": "Задача успешно удалена"}, http.StatusNoContent)
}
            
// Обработка завершения задачи
func taskDoneHandler(w http.ResponseWriter, r *http.Request) {
    id := r.URL.Query().Get("id")
    if id == "" {
       writeJson(w, map[string]string{"error": "ID не указан"}, http.StatusBadRequest)
        return
    }
                
    task, err := db.GetTask(id)
    if err != nil {
        writeJson(w, map[string]string{"error": "Задача не найдена"}, http.StatusNotFound)
        return
    }
                
    //var response = map[string]interface{}{}
                
    if task.Repeat == "" {
    // Для одноразовой задачи - удаляем
    err = db.DeleteTask(id)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка при удалении задачи: " + err.Error()}, http.StatusInternalServerError)
            return
        }
    } else {
        // Для периодической задачи - обновляем дату
        nextDate, err := utils.NextDate(time.Now(), task.Date, task.Repeat)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка расчета следующей даты: " + err.Error()}, http.StatusBadRequest)
            return
        }
                    
        err = db.UpdateDate(nextDate, id)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка обновления даты: " + err.Error()}, http.StatusInternalServerError)
            return
        }
                    
        // Проверяем обновление даты
        updatedTask, err := db.GetTask(id)
        if err != nil {
            writeJson(w, map[string]string{"error": "Ошибка получения обновленной задачи: " + err.Error()}, http.StatusInternalServerError)
            return
            }
                    
        if updatedTask.Date != nextDate {
            writeJson(w, map[string]string{"error": "Дата не обновилась в базе данных"}, http.StatusInternalServerError)
            return
            }
                    
        task.Date = nextDate
    }
                
    //writeJson(w, response, http.StatusNoContent)
	// Возвращаем пустой ответ с кодом 204
    writeJson(w, nil, http.StatusNoContent)
}