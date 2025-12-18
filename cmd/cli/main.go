package main

import (
	"cliTask/internal/application"
	"cliTask/internal/infrastructure"
	"os"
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

}
