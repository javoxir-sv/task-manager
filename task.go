package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aquasecurity/table"
)

type Task struct {
	Id          int
	Due         string
	Description string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
	Stashed     bool
	Notes       string
	Project     string
	ModifiedAt  string
	Priority    string
	Tags        []string
	Urgency     *float32
	// Wait        *time.Time // -- TODO
}

// -- TODO: Save the deleted finished tasks in the archive
// type TasksArchive []Task

type Tasks []Task

func IsValidDate(value string) bool {
	_, err := time.Parse("2006-01-02", value)
	return err == nil
}

func IsValidDays(value string) bool {
	if !strings.HasSuffix(value, "d") {
		return false
	}
	_, err := strconv.Atoi(strings.TrimSuffix(value, "d"))
	return err == nil
}

func ParseDays(value string) (int, error) {
	if !strings.HasSuffix(value, "d") {
		return 0, fmt.Errorf("invalid format: %s", value)
	}
	return strconv.Atoi(strings.TrimSuffix(value, "d"))
}

func (tasks *Tasks) UpdateTask(task Task, arguments RestContext) Task {
	for _, arg := range arguments {
		name := arg.Name
		value := arg.Value

		switch name {
		case "project":
			project := value.(string)
			task.Project = project

		case "priority":
			priority := value.(string)
			levels := []string{"L", "M", "H"}
			if slices.Contains(levels, priority) {
				task.Priority = priority
			} else {
				panic("Priority: Invalid value, has to be one of those: [L]ow | [M]edium | [H]igh")
			}

		case "notes":
			notes := value.(string)
			task.Notes = notes

		case "due":
			due := value.(string)
			currentTime := time.Now()
			var goDue string
			switch {
			case due == "today":
				goDue = currentTime.Format("2006-01-02")
			case due == "tomorrow":
				goDue = currentTime.AddDate(0, 0, 1).Format("2006-01-02")
			case IsValidDate(due):
				goDue = due
			case IsValidDays(due):
				days, err := ParseDays(due)
				if err != nil {
					panic(err)
				}
				goDue = currentTime.AddDate(0, 0, days).Format("2006-01-02")
			default:
				panic("Due: Please pass a valid date: today | tomorrow | 12d | YYYY-MM-DD")
			}
			task.Due = goDue

		case "tags":
			tags := value.([]string)
			task.Tags = tags
		}
	}
	return task
}

func (tasks *Tasks) add(context FullContext) error {
	taskId := len(*tasks) + 1
	description := context.Description
	arguments := context.Arguments
	task := Task{
		Id:          taskId,
		Description: description,
	}
	task = tasks.UpdateTask(task, arguments)
	*tasks = append(*tasks, task)
	return nil
}

func (tasks *Tasks) del(context FullContext) error {
	before := len(*tasks)
	taskId := context.TaskId
	*tasks = slices.DeleteFunc(*tasks, func(t Task) bool {
		return t.Id == taskId
	})
	if len(*tasks) == before {
		return fmt.Errorf("Task: %v doesn't exist.", taskId)
	}
	return nil
}

// something wrong here, only forks for the task with id 1
func (tasks *Tasks) modify(context FullContext) error {
	t := *tasks
	taskId := context.TaskId
	for i, currentTask := range t {
		if currentTask.Id == taskId {
			if context.Description != "" {
				t[i].Description = context.Description
			}
			if len(context.Arguments) != 0 {
				t[i] = t.UpdateTask(t[i], context.Arguments)
			}
			return nil
		}
	}
	return fmt.Errorf("Task: %v doesn't exist.", taskId)
}

// not working for now / using del instead
func (tasks *Tasks) done(context FullContext) error {
	t := *tasks
	taskId := context.TaskId
	for i, currentTask := range t {
		if currentTask.Id == taskId {
			now := time.Now()
			t[i].Completed = true
			t[i].CompletedAt = &now
			t[i].Stashed = true
		} else {
			return fmt.Errorf("Task: %v doesn't exist.", taskId)
		}
	}
	return nil
}

// -- TODO: List task fileds depending on the existence of their values
func (tasks Tasks) list() {
	table := table.New(os.Stdout)
	table.SetRowLines(false)
	table.SetHeaders("ID", "Due", "Description", "Stashed")

	for _, task := range tasks {
		if !task.Completed {
			dueStr := ""
			if task.Due != "" {
				dueStr = task.Due
			}
			table.AddRow(strconv.Itoa(task.Id), dueStr, task.Description, fmt.Sprint(task.Stashed))
		}
	}

	table.Render()
}

func (tasks Tasks) stashed() {
	table := table.New(os.Stdout)
	table.SetRowLines(false)
	table.SetHeaders("ID", "Completed At", "Description")

	for _, task := range tasks {
		if task.Completed {
			completedAtStr := ""
			if task.CompletedAt != nil {
				completedAtStr = task.CompletedAt.Format(time.RFC1123)
			}
			table.AddRow(strconv.Itoa(task.Id), completedAtStr, task.Description)
		}
	}
	table.Render()
}

// len(tasks) counts all the tasks, including finished/stashed/deleted tasks

// REPORT:
// These methods are working on some tasks but not wotking on the others.
// The last time worked on a task that had Due, but didn't work on a task without Due date.
// Just now the opposite happened, my first task i added worked which had no Due, the second didn't work
func (tasks *Tasks) Taskify(context FullContext) error {
	action := context.Action
	switch action {
	case "add":
		tasks.add(context)
	case "list":
		tasks.list()
	case "stashed":
		tasks.stashed()
	case "modify":
		tasks.modify(context)
	case "done":
		tasks.del(context)
	case "delete":
		tasks.del(context)
	default:
		// search for the task
	}
	return nil
}
