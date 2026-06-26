package TaskManagerCLI

import (
	"fmt"
	"math/rand"
)

type Task struct {
	ID        string
	Title     string
	Completed bool
}

type TaskHandler struct {
	tasks []Task
}

const id_length = 5

func (t *TaskHandler) AddTask(title string) error {

	if title == "" {
		return fmt.Errorf("Title can not be null")
	}
	rand_id := make([]byte, id_length)
	for i := 0; i < id_length; i++ {
		rand_id[i] = byte(65 + rand.Intn(26))
	}
	id := string(rand_id)
	task := Task{ID: id, Title: title, Completed: false}
	t.tasks = append(t.tasks, task)
	return nil
}
func (t *TaskHandler) ListTasks() {
	for _, task := range t.tasks {
		status := "pending"
		if task.Completed {
			status = "done"
		}
		fmt.Printf("ID: %s, Status: %s\n", task.ID, status)
	}
}

func (t *TaskHandler) CompleteTask(id string) error {
	for i := range t.tasks {
		if t.tasks[i].ID == id {
			t.tasks[i].Completed = true
			return nil
		}
	}
	return fmt.Errorf("No task found with the give ID")
}

func (t *TaskHandler) DeleteTask(id string) error {
	for i := range t.tasks {
		if t.tasks[i].ID == id {
			t.tasks = append(t.tasks[:i], t.tasks[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("No task found with the given ID: %s", id)
}

func (t *TaskHandler) ClearTask() {
	t.tasks = make([]Task, 0)
}

func (t *TaskHandler) findTaskByID(id string) *Task {
	for i := range t.tasks {
		if t.tasks[i].ID == id {
			return &t.tasks[i]
		}
	}
	return nil
}
