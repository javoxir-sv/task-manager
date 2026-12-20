package main

import (
	"fmt"
	"os"
)

func main() {
	tasks := Tasks{}

	// creating a storage and reading the saved tasks
	storage := NewStorage[Tasks]("tasks.json")
	if err := storage.Read(&tasks); err != nil {
		fmt.Fprintf(os.Stderr, "Error occurred: %v\n", err)
		os.Exit(1)
	}

	// getting the arguments
	arguments, err := getFlags()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error occurred: %v\n", err)
		os.Exit(1)
	}

	// do the action from the arguments
	if err := tasks.Taskify(arguments); err != nil {
		fmt.Fprintf(os.Stderr, "Error occurred: %v\n", err)
		os.Exit(1)
	}

	// save the results
	if err := storage.Save(tasks); err != nil {
		fmt.Fprintf(os.Stderr, "Error occurred: %v\n", err)
		os.Exit(1)
	}
}
