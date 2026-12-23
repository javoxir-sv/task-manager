package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type ArgContext struct {
	Name  string // e.g.: project | due
	Value any    // e.g.: project_name | tomorrow
}

type RestContext []ArgContext

type FullContext struct {
	Action       string
	Description  string
	TaskId       int
	FilterModify ArgContext
	Arguments    RestContext
}

func extractArguments(context []string) (RestContext, string) {
	var arguments RestContext
	var description string = ""

	var tags []string
	for _, word := range context {
		if strings.Contains(word, "+") {
			tag := strings.SplitN(word, "+", 2)[1]
			tags = append(tags, tag)
		}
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
			if !strings.Contains(word, "+") {
				description += word
			}
		}
	}
	if len(tags) != 0 {
		arguments = append(arguments, ArgContext{
			Name:  "tags",
			Value: tags,
		})
	}
	return arguments, description
}

func getFlags() (FullContext, error) {
	args := os.Args[1:]

	action := ""
	taskId := -1
	var filterArgs RestContext
	var rest_context []string
	rest_context = args

	if len(args) == 0 {
		action = "list"
		context := FullContext{
			Action: action,
		}
		return context, nil

	}
	if args[0] == "list" {
		action = "list"
		rest_context = args[1:]
	}
	if args[0] == "archive" {
		action = "archive"
		rest_context = args[1:]
	}
	if args[0] == "add" {
		action = "add"
		rest_context = args[1:]
	} else {
		for i := 0; i < 2 && i < len(args); i++ {
			word := args[i]
			switch word {
			case "modify", "delete", "done", "start", "stop":
				if len(args) < 2 {
					return FullContext{}, fmt.Errorf("not enough arguments were given.")
				}
				action = word
				if i == 0 {
					id, err := strconv.Atoi(args[1])
					if err != nil {
						filterArgs, _ = extractArguments([]string{args[1]})
						if len(filterArgs) == 0 {
							return FullContext{}, fmt.Errorf("please pass valid argument values")
						}
						taskId = -2
					} else {
						taskId = id
					}
				} else {
					id, err := strconv.Atoi(args[0])
					if err != nil {
						filterArgs, _ = extractArguments([]string{args[0]})
						if len(filterArgs) == 0 {
							return FullContext{}, fmt.Errorf("please pass valid argument values")
						}
						taskId = -2
					} else {
						taskId = id
					}
				}
				rest_context = args[2:]
			}

			if action != "" {
				break // why?
			}
		}
		actions := []string{"list", "archive", "add", "modify", "delete", "done", "start", "stop"}
		if !slices.Contains(actions, action) {
			action = "query"
			rest_context = args
		}
	}

	// extracting the rest of the arguments
	arguments, description := extractArguments(rest_context)

	var filterModify ArgContext
	if taskId == -2 {
		filterModify = filterArgs[0]
	}

	fullcontext := FullContext{
		Action:       action,
		Description:  description,
		TaskId:       taskId,
		FilterModify: filterModify,
		Arguments:    arguments,
	}
	return fullcontext, nil
}
