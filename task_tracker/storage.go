package tasktracker

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
)

type TaskStore struct {
	tasks    []Task
	filePath string
}

func NewTaskStore(filePath string) (*TaskStore, error) {
	store := &TaskStore{
		filePath: filePath,
		tasks:    []Task{},
	}
	if err := store.Load(); err != nil {
		return nil, err
	}
	return store, nil
}

func (ts *TaskStore) Load() error {
	data, err := os.ReadFile(ts.filePath)
	if err != nil {

		if errors.Is(err, os.ErrNotExist) {
			ts.tasks = []Task{}
			return os.WriteFile(ts.filePath, []byte("[]"), 0644)
		}
		return err
	}

	if len(bytes.TrimSpace(data)) == 0 {
		ts.tasks = []Task{}
		return nil
	}
	return json.Unmarshal(data, &ts.tasks)
}

func (ts *TaskStore) Save() error {
	tasks := ts.tasks
	if tasks == nil {
		tasks = []Task{}
	}
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(ts.filePath, data, 0644)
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
