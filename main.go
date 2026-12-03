package main

import (
	"time"
)

func main() {
	tasks := Tasks{}
	task := Task{}
	task.Id = len(tasks) + 1
	task.Description = "Buy milk"
	task.Completed = false
	task.CreatedAt = time.Now()
	task.Stashed = false

	tasks.add(task)
	tasks.list()
}
