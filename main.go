package main

import (
	"bufio"
	"fmt"
	"go-playground/TaskManagerCLI"

	"os"
	"strings"
)

func main() {
	// Initialize your handler
	handler := &TaskManagerCLI.TaskHandler{}
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("===================================")
	fmt.Println("    Task Manager CLI Dashboard     ")
	fmt.Println("===================================")

	for {
		// Display Menu Options
		fmt.Println("\nAvailable Commands:")
		fmt.Println("1. Add [task title]")
		fmt.Println("2. List")
		fmt.Println("3. Complete [task id]")
		fmt.Println("4. Delete [task id]")
		fmt.Println("5. Clear")
		fmt.Println("6. Exit")
		fmt.Print("\nEnter choice or command: ")

		// Read input line safely (handles spaces in titles)
		if !scanner.Scan() {
			break
		}
		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		// Split command action from arguments
		parts := strings.SplitN(input, " ", 2)
		cmd := strings.ToLower(parts[0])

		switch cmd {
		case "1", "add":
			if len(parts) < 2 {
				fmt.Println("Error: Missing task title. Usage: add <title>")
				continue
			}
			title := parts[1]
			err := handler.AddTask(title)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Task added successfully.")
			}

		case "2", "list":
			fmt.Println("\n--- Current Tasks ---")
			handler.ListTasks()

		case "3", "complete":
			if len(parts) < 2 {
				fmt.Println("Error: Missing task ID. Usage: complete <id>")
				continue
			}
			id := strings.ToUpper(parts[1]) // Matches uppercase generated IDs
			err := handler.CompleteTask(id)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Task %s marked as done.\n", id)
			}

		case "4", "delete":
			if len(parts) < 2 {
				fmt.Println("Error: Missing task ID. Usage: delete <id>")
				continue
			}
			id := strings.ToUpper(parts[1])
			err := handler.DeleteTask(id)
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Printf("Task %s deleted successfully.\n", id)
			}

		case "5", "clear":
			handler.ClearTask()
			fmt.Println("All tasks flushed.")

		case "6", "exit":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid command selection. Try again.")
		}
	}
}
