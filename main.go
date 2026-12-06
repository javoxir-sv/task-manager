package main

import ()

func main() {
	tasks := Tasks{}

	// creating a storage and reading the saved tasks
	storage := NewStorage[Tasks]("tasks.json")
	if err := storage.Read(&tasks); err != nil {
		panic(err)
	}

	// getting the arguments
	arguments := getFlags()

	// do the action from the arguments
	if err := tasks.Taskify(arguments); err != nil {
		panic(err)
	}

	// save the results
	storage.Save(tasks)
}
