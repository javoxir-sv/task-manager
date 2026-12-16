package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/fatih/color"
	"github.com/rodaine/table"
)

type Task struct {
	Id          int
	Due         *time.Time
	Description string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
	Stashed     bool
	Note        string
	Project     string
	ModifiedAt  string
	Priority    string
	Tags        []string
	Urgency     *float32
	StartedAt   *time.Time

	// Wait        *time.Time // -- TODO
}

type Tasks []Task

// yes, I couldn't come up with another variable name
func formatExquisitely(d time.Duration) string {
	isNegative := false
	if d < 0 {
		isNegative = true
	}
	d = d.Abs()
	switch {
	case d < 60*time.Second:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		days := int(d / (24 * time.Hour))
		if isNegative {
			return fmt.Sprintf("-%dd", days)
		}
		return fmt.Sprintf("%dd", days)
	}
}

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

func formatDue(due string) (bool, time.Time) {
	now := time.Now()
	empty := false
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	var actualDue time.Time
	switch {
	case due == "today":
		actualDue = startOfToday.AddDate(0, 0, 1)
	case due == "tomorrow":
		actualDue = startOfToday.AddDate(0, 0, 2)
	case IsValidDate(due):
		actualDue, _ = time.Parse("2006-01-02", due)
	case IsValidDays(due):
		days, err := ParseDays(due)
		if err != nil {
			panic(err)
		}
		actualDue = startOfToday.AddDate(0, 0, days+1)
	case due == "":
		empty = true
	default:
		panic("Due: Please pass a valid date: today | tomorrow | 12d | YYYY-MM-DD")
	}
	return empty, actualDue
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

		case "note":
			note := value.(string)
			task.Note = note

		case "due":
			due := value.(string)
			now := time.Now()
			empty := false
			startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
			var actualDue time.Time
			switch {
			case due == "today":
				actualDue = startOfToday.AddDate(0, 0, 1)
			case due == "tomorrow":
				actualDue = startOfToday.AddDate(0, 0, 2)
			case IsValidDate(due):
				actualDue, _ = time.Parse("2006-01-02", due)
			case IsValidDays(due):
				days, err := ParseDays(due)
				if err != nil {
					panic(err)
				}
				actualDue = startOfToday.AddDate(0, 0, days+1)
			case due == "":
				empty = true
			default:
				panic("Due: Please pass a valid date: today | tomorrow | 12d | YYYY-MM-DD")
			}

			if empty {
				task.Due = nil
			} else {
				task.Due = &actualDue
			}

		case "tags":
			tags := value.([]string)
			task.Tags = tags
		}
	}
	return task
}

func (tasks *Tasks) assignId() int {
	var tasksToCount Tasks
	for _, task := range *tasks {
		if !task.Stashed {
			tasksToCount = append(tasksToCount, task)
		}
	}
	var occupiedIds []int
	for _, currTask := range tasksToCount {
		occupiedIds = append(occupiedIds, currTask.Id)
	}
	slices.Sort(occupiedIds)
	for i, currId := range occupiedIds {
		if i+1 != currId {
			return i + 1
		}
	}
	return len(occupiedIds) + 1
}

func (tasks *Tasks) add(context FullContext) error {
	taskId := tasks.assignId()
	description := context.Description
	arguments := context.Arguments
	task := Task{
		Id:          taskId,
		Description: description,
		CreatedAt:   time.Now(),
	}
	task = tasks.UpdateTask(task, arguments)
	*tasks = append(*tasks, task)
	return nil
}

func (tasks *Tasks) del(context FullContext) error {
	taskId := context.TaskId

	idx := slices.IndexFunc(*tasks, func(t Task) bool {
		return t.Id == taskId
	})
	if idx == -1 {
		fmt.Printf("Task: %v doesn't exist.", taskId)
		os.Exit(1)
	}

	task := (*tasks)[idx]

	var str string
	fmt.Printf("Delete task %+v '%s'? (yes/no) ", context.TaskId, task.Description)
	fmt.Scan(&str)
	if !strings.Contains("yesYES", str) {
		return nil
	}

	before := len(*tasks)
	*tasks = slices.DeleteFunc(*tasks, func(t Task) bool {
		return t.Id == taskId
	})
	if len(*tasks) == before {
		fmt.Printf("Task: %v doesn't exist.", taskId)
		os.Exit(1)
	}
	return nil
}

func (tasks *Tasks) modify(context FullContext) error {
	t := *tasks
	taskId := context.TaskId

	var tasksToModify []int
	if taskId == -2 {
		filterName := context.FilterModify.Name
		filterVal := context.FilterModify.Value

		for idx, task := range t {
			switch filterName {
			case "project":
				if task.Project == filterVal {
					tasksToModify = append(tasksToModify, idx)
				}

			case "due":
				empty, actualDue := formatDue(fmt.Sprint(filterVal))
				if empty {
					panic("Due: Please pass a valid date: today | tomorrow | 12d | YYYY-MM-DD")
				}

				dueValue := formatExquisitely(time.Until(actualDue))

				var taskTil string
				if task.Due != nil {
					taskTil = formatExquisitely(time.Until(*task.Due))
				}
				if taskTil == dueValue {
					tasksToModify = append(tasksToModify, idx)
				}

			case "note":
				if task.Note == filterVal {
					tasksToModify = append(tasksToModify, idx)
				}
			}
		}
	}

	if taskId == -2 && len(tasksToModify) != 0 {
		for _, idx := range tasksToModify {
			if context.Description != "" {
				t[idx].Description = context.Description
			}
			if len(context.Arguments) != 0 {
				t[idx] = t.UpdateTask(t[idx], context.Arguments)
			}
		}
		return nil
	}

	idx := slices.IndexFunc(*tasks, func(t Task) bool {
		return t.Id == taskId
	})
	if idx != -1 {
		if context.Description != "" {
			t[idx].Description = context.Description
		}
		if len(context.Arguments) != 0 {
			t[idx] = t.UpdateTask(t[idx], context.Arguments)
		}
		return nil
	}
	return fmt.Errorf("Task: %v doesn't exist.", taskId)
}

func (tasks *Tasks) done(context FullContext) error {
	fmt.Println(context.TaskId)
	fmt.Println(context.Action)
	t := *tasks
	taskId := context.TaskId
	for i, currentTask := range t {
		if currentTask.Id == taskId {
			now := time.Now()
			t[i].Completed = true
			t[i].CompletedAt = &now
			t[i].Stashed = true
			return nil
		}
	}
	return fmt.Errorf("Task: %v doesn't exist.", taskId)
}

func (tasks Tasks) list(tasksToList Tasks) {
	headerFmt := color.New(color.FgGreen, color.Underline).SprintfFunc()
	columnFmt := color.New(color.FgYellow).SprintfFunc()

	has_started := false
	has_project := false
	has_due := false
	has_note := false
	has_tags := false

	for _, task := range tasksToList {
		if task.StartedAt != nil {
			has_started = true
		}
		if task.Project != "" {
			has_project = true
		}
		if task.Due != nil {
			has_due = true
		}
		if task.Note != "" {
			has_note = true
		}
		if len(task.Tags) != 0 {
			has_tags = true
		}
	}

	// Forming the header
	headers := []any{"ID"}
	if has_started {
		headers = append(headers, "Active")
	}
	headers = append(headers, "Age")
	if has_project {
		headers = append(headers, "Project")
	}
	if has_due {
		headers = append(headers, "Due")
	}
	if has_tags {
		headers = append(headers, "Tags")
	}
	if has_note {
		headers = append(headers, "Note")
	}
	headers = append(headers, "Description", "Urg")

	tbl := table.New(headers...)
	tbl.WithHeaderFormatter(headerFmt).WithFirstColumnFormatter(columnFmt)

	// Creating rows for each task
	for _, task := range tasksToList {

		var values []any
		values = append(values, task.Id)

		if has_started {
			if task.StartedAt != nil {
				startedSince := formatExquisitely(time.Since(*task.StartedAt))
				values = append(values, startedSince)
			} else {
				values = append(values, "")
			}
		}

		age := formatExquisitely(time.Since(task.CreatedAt))
		values = append(values, age)

		if has_project {
			values = append(values, task.Project)
		}
		if has_due {
			if task.Due != nil {
				till := formatExquisitely(time.Until(*task.Due))
				values = append(values, till)
			} else {
				values = append(values, "")
			}
		}
		if has_tags {
			values = append(values, strings.Join(task.Tags, ","))
		}
		if has_note {
			values = append(values, task.Note)
		}
		values = append(values, task.Description, "urg")

		if len(values) != len(headers) {
			panic("Headers or Values are more than one another, check task.go:list()")
		}
		tbl.AddRow(values...)
	}

	tbl.Print()
	count_tasks := len(tasksToList)
	if count_tasks == 1 {
		fmt.Println("\n", "1 task")
	}
	if count_tasks > 1 {
		fmt.Println("\n", len(tasksToList), "tasks")
	}
	if count_tasks == 0 {
		fmt.Println("No tasks available.")
	}

}

func (tasks *Tasks) query(context FullContext) error {
	var t Tasks
	for _, task := range *tasks {
		if !task.Stashed {
			t = append(t, task)
		}
	}
	// temporary task for comparison
	description := context.Description
	arguments := context.Arguments
	dummyTask := Task{Description: description}
	dummyTask = tasks.UpdateTask(dummyTask, arguments)

	var contenders []int
	var contenderTasks []Task

	if dummyTask.Description != "" {
		for i, task := range t {
			taskDescription := strings.Split(task.Description, " ")
			for word := range strings.SplitSeq(dummyTask.Description, " ") {
				if slices.ContainsFunc(taskDescription, func(w string) bool {
					w = strings.ToLower(w)
					word = strings.ToLower(word)
					return w == word
				}) {
					contenders = append(contenders, i)
				}
			}
		}
	} else {
		for i := range t {
			contenders = append(contenders, i)
		}
	}

	// sort and remove duplicate indices
	slices.Sort(contenders)
	contenders = slices.Compact(contenders)

	for _, idx := range contenders {
		contenderTasks = append(contenderTasks, t[idx])
	}

	// project
	var projectFilter []Task
	for _, task := range contenderTasks {
		if task.Project != "" {
			if task.Project == dummyTask.Project {
				projectFilter = append(projectFilter, task)
			}
		}
	}
	if len(projectFilter) == 0 {
		for i := range contenderTasks {
			projectFilter = append(projectFilter, contenderTasks[i])
		}
	}

	// due
	var dueFilter []Task
	for _, task := range projectFilter {
		if task.Due != nil {
			taskDue := formatExquisitely(time.Until(*task.Due))

			queryDue := ""
			if dummyTask.Due != nil {
				queryDue = formatExquisitely(time.Until(*dummyTask.Due))
			}
			if taskDue == queryDue {
				dueFilter = append(dueFilter, task)
			}
		}
	}
	if len(dueFilter) == 0 {
		for i := range projectFilter {
			dueFilter = append(dueFilter, projectFilter[i])
		}
	}

	// note
	var noteFilter []Task
	for _, task := range dueFilter {
		if task.Note != "" {
			if task.Note == dummyTask.Note {
				noteFilter = append(noteFilter, task)
			}
		}
	}

	if len(noteFilter) == 0 {
		for i := range dueFilter {
			noteFilter = append(noteFilter, dueFilter[i])
		}
	}

	tasks.list(noteFilter)
	return nil
}

func (tasks *Tasks) start(context FullContext) error {
	t := *tasks
	taskId := context.TaskId

	idx := slices.IndexFunc(*tasks, func(t Task) bool {
		return t.Id == taskId
	})
	if idx == -1 {
		fmt.Printf("Task: %v doesn't exist.", taskId)
		os.Exit(1)
	}

	if context.Action == "start" {
		now := time.Now()
		t[idx].StartedAt = &now
		fmt.Println("Task", t[idx].Id, "started.")
		return nil
	}

	t[idx].StartedAt = nil
	fmt.Println("Task", t[idx].Id, "stopped.")
	return nil
}

func (tasks *Tasks) Taskify(context FullContext) error {
	action := context.Action
	switch action {
	case "add":
		tasks.add(context)
	case "list":
		var tasksToList Tasks
		for _, task := range *tasks {
			if !task.Stashed {
				tasksToList = append(tasksToList, task)
			}
		}
		tasks.list(tasksToList)
	case "archive":
		var tasksToList Tasks
		for _, task := range *tasks {
			if task.Stashed {
				tasksToList = append(tasksToList, task)
			}
		}
		tasks.list(tasksToList)
	case "modify":
		tasks.modify(context)
	case "done":
		tasks.done(context)
	case "start":
		tasks.start(context)
	case "stop":
		tasks.start(context)
	case "query":
		tasks.query(context)
	case "delete":
		tasks.del(context)
	}
	return nil
}
