package main

import (
	"fmt"
	"time"
)

func main() {
	tasks := Tasks{}

	// create a new storage
	storage := NewStorage[Tasks]("tasks.json")

	task := Task{}
	task.Id = len(tasks) + 1
	task.Description = "Buy milk, drink some"
	task.Completed = false
	task.CreatedAt = time.Now()
	task.Stashed = false
	tasks.add(task)

	task2 := Task{}
	task2.Id = len(tasks) + 1
	task2.Description = "Get a life or two"
	now := time.Now()
	task2.Due = &now
	task2.Completed = false
	task2.CreatedAt = time.Now()
	task2.Stashed = false
	tasks.add(task2)

	tasks.list()
	tasks.delete(1)
	tasks.list()
	fmt.Println(len(tasks))

	// save
	storage.Save(tasks)
	fmt.Println("Saved to the tasks.json")
}
