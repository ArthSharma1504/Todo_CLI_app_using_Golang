package tasks

import (
	"encoding/json"
	"fmt"
	"os"
)

type Task struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Done bool   `json:"done"`
}

var taskFile = "tasks.json"

// load tasks from file
func loadTasks() []Task {
	file, _ := os.ReadFile(taskFile)
	var tasks []Task
	json.Unmarshal(file, &tasks)
	return tasks
}

// save tasks to file
func saveTasks(tasks []Task) {
	data, _ := json.MarshalIndent(tasks, "", "  ")
	os.WriteFile(taskFile, data, 0644)
}

func Add(name string) {
	tasks := loadTasks()
	newTask := Task{ID: len(tasks) + 1, Name: name, Done: false}
	tasks = append(tasks, newTask)
	saveTasks(tasks)
	fmt.Println("Added task:", name)
}

func List() {
	tasks := loadTasks()
	if len(tasks) == 0 {
		fmt.Println("No tasks found")
		return
	}
	for _, t := range tasks {
		status := "❌"
		if t.Done {
			status = "✅"
		}
		fmt.Printf("%d. %s [%s]\n", t.ID, t.Name, status)
	}
}

func MarkDone(id int) {
	tasks := loadTasks()
	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Done = true
			saveTasks(tasks)
			fmt.Println("Marked as done:", t.Name)
			return
		}
	}
	fmt.Println("Task not found")
}

func Delete(id int) {
	tasks := loadTasks()
	newTasks := []Task{}
	for _, t := range tasks {
		if t.ID != id {
			newTasks = append(newTasks, t)
		}
	}
	saveTasks(newTasks)
	fmt.Println("Deleted task with ID:", id)
}
