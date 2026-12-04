package main

import (
	"errors"
	"os"
	"slices"
	"strconv"
	"time"

	"github.com/aquasecurity/table"
)

type Task struct {
	Id          int
	Due         *time.Time
	Description string
	Completed   bool
	CreatedAt   time.Time
	CompletedAt *time.Time
	Stashed     bool
}

type Tasks []Task

func (tasks *Tasks) validFormat(task Task) error {
	if task.Description == "" {
		return errors.New("Error: Empty description is invalid for creating a task.")
	}
	return nil
}

func (tasks *Tasks) add(task Task) error {
	if err := tasks.validFormat(task); err != nil {
		return err
	}
	*tasks = append(*tasks, task)
	return nil
}

func (tasks Tasks) exists(index int) error {
	for _, task := range tasks {
		if task.Id == index {
			return nil
		}
	}
	return errors.New("Error: Task doesn't exist in the database.")
}

func (tasks *Tasks) delete(index int) error {
	for i, task := range *tasks {
		if task.Id == index {
			*tasks = slices.Delete(*tasks, i, i+1)
			return nil
		} else {
			return errors.New("Error: Task doesn't exist in the database.")
		}
	}
	return nil
}

func (tasks *Tasks) modify(task Task) error {
	if err := tasks.exists(task.Id); err != nil {
		return err
	}
	if err := tasks.validFormat(task); err != nil {
		return err
	}
	t := *tasks
	for i, taskLP := range t {
		if taskLP.Id == task.Id {
			t[i].Description = task.Description
			t[i].Due = task.Due
			return nil
		}
	}
	return nil
}

func (tasks *Tasks) done(index int) error {
	if err := tasks.exists(index); err != nil {
		return err
	}
	t := *tasks
	for i, task := range t {
		if task.Id == index {
			now := time.Now()
			t[i].Completed = true
			t[i].Stashed = true
			t[i].CompletedAt = &now
			return nil
		}
	}
	return nil
}

func (tasks Tasks) list() {
	table := table.New(os.Stdout)
	table.SetRowLines(false)
	table.SetHeaders("ID", "Due", "Description")

	for _, task := range tasks {
		if !task.Completed {
			dueStr := ""
			if task.Due != nil {
				dueStr = task.Due.Format(time.RFC1123)
			}
			table.AddRow(strconv.Itoa(task.Id), dueStr, task.Description)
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
