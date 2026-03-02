
package api

import (
    "net/http"
    "strconv"
    "13-14-final-project/pkg/db"
)

// Структура ответа
type TasksResp struct {
    Tasks []map[string]string `json:"tasks"`
}

// Обработчик для получения списка задач
func tasksHandler(w http.ResponseWriter, r *http.Request) {
    tasks, err := db.Tasks(50)
    if err != nil {
        writeJson(w, map[string]string{"error": "Ошибка получения задач: " + err.Error()},http.StatusInternalServerError)
        return
    }
    
      // Если получили nil, заменяем на пустой срез
    if tasks == nil {
        tasks = []*db.Task{}
    }
    
    var result []map[string]string
    for _, task := range tasks {
        result = append(result, map[string]string{
            "id":      strconv.FormatInt(task.ID, 10),
            "date":    task.Date,
            "title":   task.Title,
            "comment": task.Comment,
            "repeat":  task.Repeat,
        })
    }
    
    // Создаем ответ с гарантией пустого массива
    response := map[string][]map[string]string{
        "tasks": result,
    }
    
    // Если результат все еще nil, заменяем на пустой массив
    if response["tasks"] == nil {
        response["tasks"] = []map[string]string{}
    }
    
    writeJson(w, response, http.StatusOK)
}	

func init() {
    http.HandleFunc("/api/tasks", tasksHandler)
}
