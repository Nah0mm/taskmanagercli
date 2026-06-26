package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	taskmanagement "playground/TaskManagement"
	"strings"
)

var handler *taskmanagement.TaskHandler

func main() {
	handler = taskmanagement.NewTaskHandler("tasks.json")
	http.HandleFunc("/tasks", tasksRouteHandler)
	fmt.Println("Starting server on port :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Couldn't start server\n%v", err)
	}
}

func tasksRouteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		getHandler(w, r)
	case http.MethodPost:
		addHandler(w, r)
	case http.MethodPatch:
		patchHandler(w, r)
	case http.MethodDelete:
		deleteHandler(w, r)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}
func getHandler(w http.ResponseWriter, r *http.Request) {
	tasks, err := handler.LoadFromFile()
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Failed to load from file"})
		return
	}
	id := strings.ToUpper(r.URL.Query().Get("id"))
	if id == "" {
		json.NewEncoder(w).Encode(tasks)
		return
	} else {
		task, err := handler.FindTaskByID(id)
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
			return
		}
		json.NewEncoder(w).Encode(task)
	}

}
func addHandler(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Title string `json:"title"`
	}
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": "Coudln't find the title"})
		return
	}
	err := handler.AddTask(input.Title)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"message": "Task successfully created"})
}
func patchHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.ToUpper(r.URL.Query().Get("id"))
	if id == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"message": "Missing id parameter"})
		return
	}
	err := handler.CompleteTask(id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		return
	}
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"message": "Taks successfully modified"})
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.ToUpper(r.URL.Query().Get("id"))
	if id == "" {
		w.WriteHeader(http.StatusBadGateway)
		json.NewEncoder(w).Encode(map[string]string{"error": "Missing id parameter"})
		return
	}
	err := handler.RemoveTask(id)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"message": err.Error()})
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": fmt.Sprintf("Task %s deleted", id)})
}
