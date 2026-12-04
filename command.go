package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type CmdFlags struct {
	Add     string
	Modify  string
	Delete  int
	Done    int
	List    bool
	Stashed bool
}

func NewCmdFlags() *CmdFlags {
	cf := CmdFlags{}
	flag.StringVar(&cf.Add, "add", "", "Add a new task")
	flag.StringVar(&cf.Modify, "modify", "", "Modify an existing task")
	flag.IntVar(&cf.Delete, "delete", -1, "Delete a task")
	flag.IntVar(&cf.Done, "done", -1, "Finish a task")
	flag.BoolVar(&cf.List, "list", false, "List all the tasks")
	flag.BoolVar(&cf.Stashed, "stashed", false, "List all the stashed, deleted, finished tasks")

	flag.Parse()
	return &cf
}

func (cf *CmdFlags) Execute(tasks *Tasks) {
	switch {
	case cf.List:
		tasks.list()

	case cf.Add != "":
		count := len(*tasks)
		new_task := Task{Id: count + 1, Description: cf.Add}
		tasks.add(new_task)
	case cf.Modify != "":
		parts := strings.SplitN(cf.Modify, ":", 2)
		if len(parts) != 2 {
			fmt.Println("Error: Invalid format for modifying the task. please use <index>:<new description>")
			os.Exit(1)
		}
		index, err := strconv.Atoi(parts[0])
		if err != nil {
			fmt.Println("Error: Invalid index for edit.")
			os.Exit(1)
		}
		t := *tasks // I wonder why do I need tasks.modify
		for i, task := range *tasks {
			if task.Id == index {
				t[i].Description = parts[1]
				//tasks.modify(task)
			}
		}

	case cf.Stashed:
		tasks.stashed()
	case cf.Delete != -1:
		tasks.delete(cf.Delete)
	case cf.Done != -1:
		tasks.done(cf.Done)
	default:
		fmt.Println("Invalid command.")
	}
}
