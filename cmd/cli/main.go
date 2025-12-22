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
	markInProgressUC := application.MarkTaskProgressUseCase{Repo: repo, Now: now}
	markDoneUC := application.MarkDoneUseCase{Repo: repo, Now: now}
	deleteUC := application.DeleteTaskUseCase{Repo: repo}

	command := args[0]

	switch command {
	case "add":
		handleAdd(&addUC, args[1:])
	case "list":
		handleList(&listUC, args[1:])
	case "update":
		handleUpdate(&updateUC, args[1:])
	case "mark-in-progress":
		handleMarkInProgress(&markInProgressUC, args[1:])
	case "mark-done":
		handleMarkDone(&markDoneUC, args[1:])
	case "delete":
		handleDelete(&deleteUC, args[1:])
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
	fmt.Println("  taskcli mark-in-progress <id>")
	fmt.Println("  taskcli mark-done <id>")
	fmt.Println("  taskcli deleted")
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

// == mark-in-progress ==
func handleMarkInProgress(uc *application.MarkTaskProgressUseCase, args []string) {
	if len(args) == 0 {
		fmt.Println("Error: task id is required")
		fmt.Println("Usage: taskcli mark-in-progress <id>")
		return
	}

	id := 0
	if _, err := fmt.Sscanf(args[0], "%d", &id); err != nil {
		fmt.Println("Error: invalid task id")
		return
	}

	task, err := uc.Execute(id)
	if err != nil {
		fmt.Println("Error marking task in-progress", err)
		return
	}

	fmt.Printf("Task marked as in-progress (ID: %d)\n", task.ID)

}

// == mark done ==
func handleMarkDone(uc *application.MarkDoneUseCase, args []string) {
	if len(args) == 0 {
		fmt.Println("Error: task id is required")
		fmt.Println("Usage: taskcli mark-in-done <id>")
		return
	}

	id := 0
	if _, err := fmt.Sscanf(args[0], "%d", &id); err != nil {
		fmt.Println("Error: invalid task id")
		return
	}

	task, err := uc.Execute(id)
	if err != nil {
		fmt.Println("Error marking task done", err)
		return
	}

	fmt.Printf("Task marked as done (ID: %d)\n", task.ID)
}

// == delete ==
func handleDelete(uc *application.DeleteTaskUseCase, args []string) {
	if len(args) == 0 {
		fmt.Println("Error: task id is deleted")
		fmt.Println("Usage: taskcli delete <id>")
		return
	}

	if args[0] == "all" {
		tasks, err := uc.Repo.GetAll()
		if err != nil {
			fmt.Println("Error getting tasks", err)
			return
		}

		if len(tasks) == 0 {
			fmt.Println("No tasks to delete")
			return
		}

		for _, t := range tasks {
			if err := uc.Execute(t.ID); err != nil {
				fmt.Println("Error deleting task:", err)
				return
			}
		}
		fmt.Println("All tasks deleted successfully")
		return
	}

	id := 0
	if _, err := fmt.Sscanf(args[0], "%d", &id); err != nil {
		fmt.Println("Error: invalid task id")
		return
	}

	err := uc.Execute(id)
	if err != nil {
		fmt.Println("Error deleted task", err)
		return
	}

	fmt.Printf("Task deleted as done (ID: %d)\n", id)
}
