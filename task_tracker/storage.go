package tasktracker

import (
	"fmt"
	"slices"
)

type TaskStore struct {
	tasks []Task
}

func (ts *TaskStore) SaveTask(task Task) {
	ts.tasks = append(ts.tasks, task)
}

func (ts *TaskStore) GetLastId() int {
	maxID := 0
	for _, task := range ts.tasks {
		if task.Id > maxID {
			maxID = task.Id
		}
	}
	return maxID
}

func (ts *TaskStore) GetTaskByID(taskID int) (*Task, error) {
	for i := range ts.tasks {
		if ts.tasks[i].Id == taskID {
			return &ts.tasks[i], nil
		}
	}
	return &Task{}, fmt.Errorf("task with ID %d not found", taskID)
}

func (ts *TaskStore) DeleteTaskByID(taskID int) error {
	for i, task := range ts.tasks {
		if task.Id == taskID {
			ts.tasks = slices.Delete(ts.tasks, i, i+1)
			return nil
		}
	}
	return fmt.Errorf("task with ID %d not found", taskID)
}
