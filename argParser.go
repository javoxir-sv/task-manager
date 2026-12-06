package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type ArgContext struct {
	Name  string // e.g.: project | due
	Value any    // e.g.: project_name | tomorrow
}

type RestContext []ArgContext

type FullContext struct {
	Action      string
	Description string
	TaskId      int
	Arguments   RestContext
}

func extractArguments(context []string) (RestContext, string) {
	var arguments RestContext
	var description string = ""

	for _, word := range context {
		if strings.Contains(word, ":") {
			arg_val := strings.SplitN(word, ":", 2)
			argument, value := arg_val[0], arg_val[1]

			var parsedValue any = value

			if argument == "tags" {
				parsedValue = strings.Split(value, ",")
			}

			arguments = append(arguments, ArgContext{
				Name:  argument,
				Value: parsedValue,
			})
		} else {
			if description != "" {
				description += " "
			}
			description += word
		}
	}
	return arguments, description
}

func getFlags() FullContext {
	// check if arguments are passed
	args := os.Args[1:]

	// getting the key actions
	var action string = ""
	var taskId string = "-1"
	var rest_context []string
	// I think this one's not copying
	rest_context = args

	if len(args) == 0 {
		action = "list"
		context := FullContext{
			Action: action,
		}
		return context

	}
	if args[0] == "list" {
		action = "list"
		rest_context = args[1:]
	}
	if args[0] == "add" {
		action = "add"
		rest_context = args[1:]
	}
	if args[0] == "stashed" {
		action = "stashed"
		rest_context = args[1:]
	} else {
		for i := 0; i < 2 && i < len(args); i++ {
			word := args[i]
			switch word {
			case "modify", "delete", "done":
				if len(args) < 2 {
					fmt.Println("Not enough arguments were given.")
					os.Exit(1) // do smth with errors
				}
				action = word
				if i == 0 {
					taskId = args[1]
				} else {
					taskId = args[0]
				}
				rest_context = args[2:]
			}

			if action != "" {
				break
			}
		}
	}

	// extracting the rest of the arguments
	arguments, description := extractArguments(rest_context)

	id, err := strconv.Atoi(taskId)
	if err != nil {
		panic(err)
	}

	fullcontext := FullContext{
		Action:      action,
		Description: description,
		TaskId:      id,
		Arguments:   arguments,
	}
	return fullcontext
}
