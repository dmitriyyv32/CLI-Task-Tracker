package main

import (
	"cliTask/internal/application"
	"cliTask/internal/domain"
	"cliTask/internal/infrastructure"
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		printHelp()
		return
	}

	// инициализруем зависимости
	repo := &infrastructure.JSONTaskRepo{FilePath: "tasks.json"}
	now := time.Now

	addUC := application.AddTaskUseCase{Repo: repo, Now: now}
	listUC := application.ListTasksUseCase{Repo: repo}
	updateUC := application.UpdateTaskUseCase{Repo: repo, Now: now}

	command := args[0]

	switch command {
	case "add":
		handleAdd(&addUC, args[1:])
	case "list":
		handleList(&listUC, args[1:])
	case "update":
		handleUpdate(&updateUC, args[1:])
	default:
		fmt.Println("Unknown command:", command)
		printHelp()
	}
}

func printHelp() {
	fmt.Println("Task Tracker CLI")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  taskcli add \"description\"")
	fmt.Println("  taskcli list [todo|in-progress|done]")
	fmt.Println("  taskcli update <id> \"new description\"")
}

// == add ==

func handleAdd(uc *application.AddTaskUseCase, args []string) {
	if len(args) == 0 {
		fmt.Println("Error: description is required")
		fmt.Println("Usage: taskcli add \"description\"")
		return
	}

	description := strings.Join(args, " ")

	task, err := uc.Execute(description)
	if err != nil {
		fmt.Println("Error adding task:", err)
		return
	}

	fmt.Printf("Task added successfully (ID: %d)\n", task.ID)
}

// ==list==

func handleList(uc *application.ListTasksUseCase, args []string) {
	var statusFilter *domain.TaskStatus

	if len(args) > 0 {
		s, err := domain.ParseTaskStatus(args[0])
		if err != nil {
			fmt.Println("Error:", err)
			fmt.Println("Valid statuses: todo, in-progress, done")
			return
		}
		statusFilter = &s
	}

	tasks, err := uc.Execute(statusFilter)
	if err != nil {
		fmt.Println("Error listing tasks:", err)
		return
	}

	if len(tasks) == 0 {
		fmt.Println("Not tasks found")
		return
	}

	for _, t := range tasks {
		fmt.Printf("%d | %s | %s | %s | %s\n",
			t.ID,
			t.Status,
			t.Description,
			t.CreatedAt.Format(time.RFC3339),
			t.UpdatedAt.Format(time.RFC3339),
		)
	}

}

// == update ==
func handleUpdate(uc *application.UpdateTaskUseCase, args []string) {
	if len(args) < 2 {
		fmt.Println("Error: id and new description are required")
		fmt.Println("Usage: taskcli update <id> \"new description\"")
		return
	}

	// Парсим ID из первого аргумента
	id := 0
	if _, err := fmt.Sscanf(args[0], "%d", &id); err != nil {
		fmt.Println("Error: invalid task id")
		return
	}
	// Собираем описание из оставшихся аргументов
	description := strings.Join(args[1:], " ")

	task, err := uc.Execute(id, description)
	if err != nil {
		fmt.Println("Error updating task:", err)
		return
	}

	fmt.Printf("Task updated successfully (ID: %d)\n", task.ID)
}
