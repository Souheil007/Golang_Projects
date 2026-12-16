package tasktracker

import "time"

type TaskStatus string

const (
	StatusTodo       TaskStatus = "todo"
	StatusInProgress TaskStatus = "in-progress"
	StatusDone       TaskStatus = "done"
)

type Task struct {
	Id          int        `json:"id"`
	Description string     `json:"description"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

func CreateTask(storage *TaskStore, description string) Task {
	now := time.Now()
	lastID := storage.GetLastId()
	newTask := Task{
		Id:          lastID + 1,
		Description: description,
		Status:      StatusTodo,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	storage.SaveTask(newTask)
	return newTask
}

func UpdateTask(storage *TaskStore, taskID int, description string) (Task, error) {
	task, err := storage.GetTaskByID(taskID)
	if err != nil {
		return Task{}, err
	}
	task.Description = description
	now := time.Now()
	task.UpdatedAt = now

	return *task, nil
}

func DeleteTask(storage *TaskStore, taskID int) error {
	err := storage.DeleteTaskByID(taskID)
	if err != nil {
		return err
	}
	return nil
}

func MarkInProgress(storage *TaskStore, taskID int) error {
	return UpdateTaskStatus(storage, taskID, StatusInProgress)

}

func MarkDone(storage *TaskStore, taskID int) error {
	return UpdateTaskStatus(storage, taskID, StatusDone)
}

func UpdateTaskStatus(storage *TaskStore, taskID int, taskStatus TaskStatus) error {
	task, err := storage.GetTaskByID(taskID)
	if err != nil {
		return err
	}
	task.Status = taskStatus
	task.UpdatedAt = time.Now()
	return nil
}

func ListTasksByStatus(storage *TaskStore, status TaskStatus) []Task {
	if status == "" {
		return storage.tasks
	}

	var filtered []Task
	for _, task := range storage.tasks {
		if task.Status == status {
			filtered = append(filtered, task)
		}
	}
	return filtered
}
