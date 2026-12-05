package main

import (
	"fmt"
)

func main() {
	tasks := Tasks{}
	storage := NewStorage[Tasks]("tasks.json")

	argumentsss := getFlags()
	fmt.Printf("Action=%s \nDesc=%q \nID=%d \nArgs=%+v\n",
		argumentsss.Action,
		argumentsss.Description,
		argumentsss.TaskId,
		argumentsss.Arguments,
	)

	storage.Read(&tasks)
	storage.Save(tasks)
}
