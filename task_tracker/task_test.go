package tasktracker

import (
	"fmt"
	"testing"
)

func TestTask(t *testing.T) {
	storage := TaskStore{}

	CreateTask(&storage, "this is souheil first task")

	CreateTask(&storage, "this is souheil second task")
	fmt.Printf("first task is running : ")
	for _, task := range storage.tasks {
		fmt.Print(task.Id)
		fmt.Print(task.Description)
		fmt.Println()
	}
}
