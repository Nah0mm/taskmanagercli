package taskmanagement

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
)

const id_length = 4

type Task struct {
	ID        string
	Title     string `json:"title"`
	Completed bool
}

type TaskHandler struct {
	Tasks []Task
	file  string
}

func NewTaskHandler(file string) *TaskHandler {
	return &TaskHandler{
		Tasks: []Task{},
		file:  file,
	}
}

func (t *TaskHandler) SaveToFile() error {
	data, err := json.MarshalIndent(t.Tasks, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(t.file, data, 0660)
}
func (t *TaskHandler) LoadFromFile() (*[]Task, error) {
	data, err := os.ReadFile(t.file)
	if err != nil {
		if os.IsNotExist(err) {
			t.Tasks = []Task{}
			return &t.Tasks, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, &t.Tasks); err != nil {
		return nil, err
	}
	return &t.Tasks, nil
}

func (t *TaskHandler) AddTask(title string) error {
	if title == "" {
		return fmt.Errorf("Title can not be empty")
	}
	if _, err := t.LoadFromFile(); err != nil {
		return fmt.Errorf("failed to sync data prior to add: %v", err)
	}
	rand_id := make([]byte, id_length)
	for i := 0; i < id_length; i++ {
		rand_id[i] = byte(65 + rand.Intn(26))
	}
	id := string(rand_id)
	newTask := Task{ID: id, Title: title, Completed: false}
	t.Tasks = append(t.Tasks, newTask)
	return t.SaveToFile()

}
func (t *TaskHandler) ListTasks() {
	if _, err := t.LoadFromFile(); err != nil {
		fmt.Printf("Error loading file")
	}
	for _, task := range t.Tasks {
		status := "pending"
		if task.Completed {
			status = "done"
		}
		fmt.Printf("ID: %s | Task: %s | Status: %s\n", task.ID, task.Title, status)
	}
}

func (t *TaskHandler) CompleteTask(id string) error {
	if _, err := t.LoadFromFile(); err != nil {
		fmt.Printf("Error loading file")
	}
	len := len(t.Tasks)
	for i := range t.Tasks {
		if len == 1 {
			t.Tasks[i].Completed = true
			return t.SaveToFile()
		} else if t.Tasks[i].ID == id {
			t.Tasks[i].Completed = true
			return t.SaveToFile()
		}
	}
	return fmt.Errorf("No Task found with given ID")
}

func (t *TaskHandler) RemoveTask(id string) error {
	if _, err := t.LoadFromFile(); err != nil {
		fmt.Printf("Error loading file")
	}
	for i := range t.Tasks {
		if id == t.Tasks[i].ID {
			t.Tasks = append(t.Tasks[:i], t.Tasks[i+1:]...)
			t.SaveToFile()
			return nil
		}
	}
	return fmt.Errorf("Task not found")
}

func (t *TaskHandler) RemoveTasks() error {
	if _, err := t.LoadFromFile(); err != nil {
		return err
	}
	t.Tasks = make([]Task, 0)
	return t.SaveToFile()
}

func (t *TaskHandler) FindTaskByID(id string) (*Task, error) {
	if _, err := t.LoadFromFile(); err != nil {
		fmt.Printf("Error loading file")
	}
	for i := range t.Tasks {
		if t.Tasks[i].ID == id {
			return &t.Tasks[i], nil
		}
	}
	return nil, fmt.Errorf("No task found")
}
