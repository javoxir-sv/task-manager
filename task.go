package main

import (
	"fmt"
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
	ModifiedAt  *time.Time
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
		if isNegative {
			return fmt.Sprintf("-%ds", int(d.Seconds()))
		}
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		if isNegative {
			return fmt.Sprintf("-%dm", int(d.Minutes()))
		}
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		if isNegative {
			return fmt.Sprintf("-%dh", int(d.Hours()))
		}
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

func formatDue(due string) (bool, *time.Time, error) {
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
			return false, nil, err
		}
		actualDue = startOfToday.AddDate(0, 0, days+1)
	case due == "":
		empty = true
	default:
		return false, nil, fmt.Errorf("due: please pass a valid date: today | tomorrow | 12d | YYYY-MM-DD")
	}
	return empty, &actualDue, nil
}

func (tasks Tasks) updateArguments(task Task, arguments RestContext) (Task, error) {
	for _, arg := range arguments {
		name := arg.Name
		value := arg.Value

		switch name {
		case "project":
			project, ok := value.(string)
			if !ok {
				return Task{}, fmt.Errorf("project: expected string, got %T", value)
			}
			task.Project = project

		case "priority":
			priority, ok := value.(string)
			if !ok {
				return Task{}, fmt.Errorf("priority: expected one of [L]ow | [M]edium | [H]igh, got %T", value)
			}
			levels := []string{"", "L", "M", "H"}
			if slices.Contains(levels, priority) {
				task.Priority = priority
			} else {
				return Task{}, fmt.Errorf("priority: expected one of [L]ow | [M]edium | [H]igh, got %T", value)
			}

		case "note":
			note, ok := value.(string)
			if !ok {
				return Task{}, fmt.Errorf("note: expected string, got %T", value)
			}
			task.Note = note

		case "due":
			s, ok := value.(string)
			if !ok {
				return Task{}, fmt.Errorf("due: expected string, got %T", value)
			}
			empty, actualDue, err := formatDue(s)
			if err != nil {
				return Task{}, err
			}
			if empty {
				task.Due = nil
			} else {
				task.Due = actualDue
			}

		case "tags":
			tags, ok := value.([]string)
			if !ok {
				return Task{}, fmt.Errorf("tags: expected []string, got %T", value)
			}
			if (len(tags) == 1 || len(tags) == 0) && tags[0] == "" {
				task.Tags = nil
			} else {
				task.Tags = tags
			}
		default:
			return Task{}, fmt.Errorf("argument '%s' doesnt exist.", name)
		}
	}
	return task, nil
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
	var err error
	task, err = tasks.updateArguments(task, arguments)
	if err != nil {
		return err
	}
	*tasks = append(*tasks, task)
	return nil
}

func (tasks *Tasks) filterTasks(context FullContext) ([]int, error) {
	var filteredIds []int
	if context.TaskId == -2 {
		filterName := context.FilterModify.Name
		filterVal := context.FilterModify.Value

		for _, task := range *tasks {
			if task.Stashed {
				continue
			}
			switch filterName {
			case "project":
				if task.Project == filterVal {
					filteredIds = append(filteredIds, task.Id)
				}

			case "due":
				empty, actualDue, err := formatDue(fmt.Sprint(filterVal))
				if err != nil {
					return filteredIds, err
				}
				if empty {
					return filteredIds, fmt.Errorf("due: please pass a valid date: today | tomorrow | 12d | YYYY-MM-DD")
				}

				dueValue := formatExquisitely(time.Until(*actualDue))

				var taskTil string
				if task.Due != nil {
					taskTil = formatExquisitely(time.Until(*task.Due))
				}
				if taskTil == dueValue {
					filteredIds = append(filteredIds, task.Id)
				}

			case "note":
				if task.Note == filterVal {
					filteredIds = append(filteredIds, task.Id)
				}
			default:
				return filteredIds, fmt.Errorf("argument '%s' doesnt exist.", filterName)
			}
		}
		if len(filteredIds) == 0 {
			return filteredIds, fmt.Errorf("tasks not found")
		}
	}

	return filteredIds, nil
}

func (tasks *Tasks) remove(context FullContext) error {
	t := *tasks
	taskId := context.TaskId

	tasksToDelete, err := t.filterTasks(context)
	if err != nil {
		return err
	}

	if taskId == -2 && len(tasksToDelete) != 0 {
		// ask for confirmation
		var str string
		fmt.Printf("Delete tasks %+v? (yes/no) ", tasksToDelete)
		_, err := fmt.Scan(&str)
		if err != nil {
			return err
		}
		if !strings.Contains("yesYES", str) {
			return nil
		}

		// delete the tasks
		for _, idx := range tasksToDelete {
			*tasks = slices.DeleteFunc(*tasks, func(tt Task) bool {
				return tt.Id == idx
			})
			if len(*tasks) == len(t) {
				return fmt.Errorf("task %v doesn't exist.", taskId)
			}
		}
		return nil
	}

	idx := slices.IndexFunc(t, func(t Task) bool {
		return t.Id == taskId
	})
	if idx != -1 {
		// ask for confirmation
		var str string
		fmt.Printf("Delete task %+v '%s'? (yes/no) ", taskId, t[idx].Description)
		_, err := fmt.Scan(&str)
		if err != nil {
			return err
		}
		if !strings.Contains("yesYES", str) {
			return nil
		}

		// delete the task
		*tasks = slices.DeleteFunc(*tasks, func(tt Task) bool {
			return tt.Id == taskId
		})
		if len(*tasks) == len(t) {
			return fmt.Errorf("task %v doesn't exist.", taskId)
		}
		return nil
	}
	return fmt.Errorf("task %v doesn't exist.", taskId)
}

func (tasks *Tasks) modify(context FullContext) error {
	t := *tasks
	taskId := context.TaskId

	tasksToModify, err := t.filterTasks(context)
	if err != nil {
		return err
	}

	if taskId == -2 && len(tasksToModify) != 0 {
		for _, currId := range tasksToModify {
			idx := slices.IndexFunc(*tasks, func(t Task) bool {
				return t.Id == currId
			})
			if idx == -1 {
				return fmt.Errorf("task %v doesn't exist.", currId)
			}
			now := time.Now()
			t[idx].ModifiedAt = &now
			if context.Description != "" {
				t[idx].Description = context.Description
			}
			if len(context.Arguments) != 0 {
				var err error
				t[idx], err = t.updateArguments(t[idx], context.Arguments)
				if err != nil {
					return err
				}
			}
		}
		return nil
	}

	idx := slices.IndexFunc(*tasks, func(t Task) bool {
		return t.Id == taskId
	})
	if idx != -1 {
		now := time.Now()
		t[idx].ModifiedAt = &now
		if context.Description != "" {
			t[idx].Description = context.Description
		}
		if len(context.Arguments) != 0 {
			var err error
			t[idx], err = t.updateArguments(t[idx], context.Arguments)
			if err != nil {
				return err
			}
		}
		return nil
	}
	return fmt.Errorf("task %v doesn't exist.", taskId)
}

func (tasks *Tasks) finish(context FullContext) error {
	t := *tasks
	taskId := context.TaskId

	tasksToModify, err := t.filterTasks(context)
	if err != nil {
		return err
	}

	if taskId == -2 && len(tasksToModify) != 0 {
		for _, currId := range tasksToModify {
			idx := slices.IndexFunc(*tasks, func(t Task) bool {
				return t.Id == currId
			})
			if idx == -1 {
				return fmt.Errorf("task %v doesn't exist.", currId)
			}
			now := time.Now()
			t[idx].Id = 0
			t[idx].Completed = true
			t[idx].CompletedAt = &now
			t[idx].Stashed = true
		}
		return nil
	}

	idx := slices.IndexFunc(*tasks, func(t Task) bool {
		return t.Id == taskId
	})
	if idx == -1 {
		return fmt.Errorf("task %v doesn't exist.", taskId)
	}
	now := time.Now()
	t[idx].Id = 0
	t[idx].Completed = true
	t[idx].CompletedAt = &now
	t[idx].Stashed = true
	return nil
}

func (tasks Tasks) list(tasksToList Tasks) error {
	headerFmt := color.New(color.FgGreen, color.Underline).SprintfFunc()
	columnFmt := color.New(color.FgYellow).SprintfFunc()

	has_completed := false
	has_started := false
	has_project := false
	has_due := false
	has_note := false
	has_tags := false
	has_priority := false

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
		if task.Priority != "" {
			has_priority = true
		}
		if task.CompletedAt != nil {
			has_completed = true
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
	if has_completed {
		headers = append(headers, "Completed")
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
	headers = append(headers, "Description")

	if has_priority {
		headers = append(headers, "Priority")
	}

	headers = append(headers, "Urg")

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

		if has_completed {
			values = append(values, task.CompletedAt.Format("2006-01-02"))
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

		values = append(values, task.Description)
		if has_priority {
			values = append(values, task.Priority)
		}

		values = append(values, "0.0")

		if len(values) != len(headers) {
			return fmt.Errorf("headers or values are more than one another, check task.go:list()")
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
	return nil

}

func (tasks *Tasks) query(context FullContext) error {
	var t Tasks
	for _, task := range *tasks {
		if !task.Stashed {
			t = append(t, task)
		}
	}
	// sample task for comparison
	description := context.Description
	arguments := context.Arguments
	dummyTask := Task{Description: description}
	var err error
	dummyTask, err = tasks.updateArguments(dummyTask, arguments)
	if err != nil {
		return err
	}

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

	// tags
	var tagsFilter []Task
	for _, task := range dueFilter {
		if len(task.Tags) != 0 {
			contains := false
			for _, tagy := range dummyTask.Tags {
				if slices.Contains(task.Tags, tagy) {
					contains = true
				}
			}
			if contains {
				tagsFilter = append(tagsFilter, task)
			}
		}
	}
	if len(tagsFilter) == 0 {
		for i := range dueFilter {
			tagsFilter = append(tagsFilter, dueFilter[i])
		}
	}

	// note
	var noteFilter []Task
	for _, task := range tagsFilter {
		if task.Note != "" {
			if task.Note == dummyTask.Note {
				noteFilter = append(noteFilter, task)
			}
		}
	}

	if len(noteFilter) == 0 {
		for i := range tagsFilter {
			noteFilter = append(noteFilter, tagsFilter[i])
		}
	}

	// if filters have no match then return 0 tasks
	if len(noteFilter) == len(t) {
		return tasks.list([]Task{})
	}

	return tasks.list(noteFilter)
}

func (tasks *Tasks) start(context FullContext) error {
	t := *tasks
	taskId := context.TaskId

	tasksToModify, err := t.filterTasks(context)
	if err != nil {
		return err
	}

	if taskId == -2 && len(tasksToModify) != 0 {
		for _, currId := range tasksToModify {
			idx := slices.IndexFunc(*tasks, func(t Task) bool {
				return t.Id == currId
			})
			if idx == -1 {
				return fmt.Errorf("task %v doesn't exist.", currId)
			}
			if context.Action == "start" {
				now := time.Now()
				t[idx].StartedAt = &now
				fmt.Println("Task", t[idx].Id, "started.")
				continue
			}

			t[idx].StartedAt = nil
			fmt.Println("Task", t[idx].Id, "stopped.")
		}
		return nil
	}

	idx := slices.IndexFunc(*tasks, func(t Task) bool {
		return t.Id == taskId
	})
	if idx == -1 {
		return fmt.Errorf("task %v doesn't exist.", taskId)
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
	var err error
	switch action {
	case "add":
		err = tasks.add(context)
	case "list":
		var tasksToList Tasks
		for _, task := range *tasks {
			if !task.Stashed {
				tasksToList = append(tasksToList, task)
			}
		}
		err = tasks.list(tasksToList)
	case "archive":
		var tasksToList Tasks
		for _, task := range *tasks {
			if task.Stashed {
				tasksToList = append(tasksToList, task)
			}
		}
		err = tasks.list(tasksToList)
	case "modify":
		err = tasks.modify(context)
	case "done":
		err = tasks.finish(context)
	case "start":
		err = tasks.start(context)
	case "stop":
		err = tasks.start(context)
	case "query":
		err = tasks.query(context)
	case "delete":
		err = tasks.remove(context)
	default:
		return fmt.Errorf("an unrecognized action")
	}
	return err
}
