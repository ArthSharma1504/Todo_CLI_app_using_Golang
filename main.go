package main

import (
	"fmt"
	"os"
	"strconv"

	"todo-cli/tasks"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: todo-cli [add|list|done|delete] [task]")
		return
	}

	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Task description required")
			return
		}
		task := os.Args[2]
		tasks.Add(task)
	case "list":
		tasks.List()
	case "done":
		if len(os.Args) < 3 {
			fmt.Println("Task ID required")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		tasks.MarkDone(id)
	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Task ID required")
			return
		}
		id, _ := strconv.Atoi(os.Args[2])
		tasks.Delete(id)
	default:
		fmt.Println("Unknown command")
	}
}
