package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type CmdFlags struct {
	Add  string
	Del  int
	Edit string
	Done int
	List bool
}

func NewCmdFlags() *CmdFlags {
	cf := CmdFlags{}
	flag.StringVar(&cf.Add, "add", "", "Add a new task specify title/description")
	flag.StringVar(&cf.Edit, "edit", "", "Edit a task by index & specify a new title/description. id:new_title")
	flag.IntVar(&cf.Del, "del", -1, "Delete a task by passing index")
	flag.IntVar(&cf.Done, "done", -1, "Finish a task")
	flag.BoolVar(&cf.List, "list", false, "List all the tasks")

	flag.Parse()

	return &cf
}

func (cf *CmdFlags) Execute(todos *Todos) {
	switch {
	case cf.List:
		todos.print()
	case cf.Add != "":
		todos.add(cf.Add)
	case cf.Edit != "":
		parts := strings.SplitN(cf.Edit, ":", 2)
		if len(parts) != 2 {
			fmt.Println("Error: Invalid format for edit. Please use index:new_description")
			os.Exit(1)
		}
		index, err := strconv.Atoi(parts[0])
		if err != nil {
			fmt.Println("Error: Invalid index for edit.")
			os.Exit(1)
		}
		todos.edit(index, parts[1])
	case cf.Done != -1:
		todos.done(cf.Done)
	case cf.Del != -1:
		todos.delete(cf.Del)
	default:
		fmt.Println("Invalid command.")
	}
}
