package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"tasktracker"
)

const dbFileName = "tasks.json"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) < 1 {
		printUsage()
		return fmt.Errorf("missing command")
	}

	store, err := tasktracker.NewTaskStore(dbFileName)
	if err != nil {
		return fmt.Errorf("failed to load tasks: %w", err)
	}

	switch args[0] {
	case "add":
		if len(args) != 2 {
			return fmt.Errorf("usage: task-cli add \"<description>\"")
		}
		description := strings.TrimSpace(args[1])
		if description == "" {
			return fmt.Errorf("task description cannot be empty")
		}
		task := tasktracker.CreateTask(store, description)
		if err := store.Save(); err != nil {
			return fmt.Errorf("failed to save tasks: %w", err)
		}
		fmt.Printf("Task added successfully (ID: %d)\n", task.Id)

	case "update":
		if len(args) != 3 {
			return fmt.Errorf("usage: task-cli update <id> \"<description>\"")
		}
		id, err := parseID(args[1])
		if err != nil {
			return err
		}
		description := strings.TrimSpace(args[2])
		if description == "" {
			return fmt.Errorf("task description cannot be empty")
		}
		if _, err := tasktracker.UpdateTask(store, id, description); err != nil {
			return err
		}
		if err := store.Save(); err != nil {
			return fmt.Errorf("failed to save tasks: %w", err)
		}
		fmt.Printf("Task %d updated successfully\n", id)

	case "delete":
		if len(args) != 2 {
			return fmt.Errorf("usage: task-cli delete <id>")
		}
		id, err := parseID(args[1])
		if err != nil {
			return err
		}
		if err := tasktracker.DeleteTask(store, id); err != nil {
			return err
		}
		if err := store.Save(); err != nil {
			return fmt.Errorf("failed to save tasks: %w", err)
		}
		fmt.Printf("Task %d deleted successfully\n", id)

	case "mark-in-progress":
		if len(args) != 2 {
			return fmt.Errorf("usage: task-cli mark-in-progress <id>")
		}
		id, err := parseID(args[1])
		if err != nil {
			return err
		}
		if err := tasktracker.MarkInProgress(store, id); err != nil {
			return err
		}
		if err := store.Save(); err != nil {
			return fmt.Errorf("failed to save tasks: %w", err)
		}
		fmt.Printf("Task %d marked as in-progress\n", id)

	case "mark-done":
		if len(args) != 2 {
			return fmt.Errorf("usage: task-cli mark-done <id>")
		}
		id, err := parseID(args[1])
		if err != nil {
			return err
		}
		if err := tasktracker.MarkDone(store, id); err != nil {
			return err
		}
		if err := store.Save(); err != nil {
			return fmt.Errorf("failed to save tasks: %w", err)
		}
		fmt.Printf("Task %d marked as done\n", id)

	case "list":
		var status tasktracker.TaskStatus
		if len(args) == 2 {
			switch tasktracker.TaskStatus(args[1]) {
			case tasktracker.StatusTodo, tasktracker.StatusInProgress, tasktracker.StatusDone:
				status = tasktracker.TaskStatus(args[1])
			default:
				return fmt.Errorf("invalid status %q (expected: todo, in-progress, done)", args[1])
			}
		} else if len(args) > 2 {
			return fmt.Errorf("usage: task-cli list [todo|in-progress|done]")
		}

		tasks := tasktracker.ListTasksByStatus(store, status)
		if len(tasks) == 0 {
			fmt.Println("No tasks found.")
			return nil
		}
		for _, task := range tasks {
			fmt.Printf("[%d] (%s) %s (updated: %s)\n",
				task.Id,
				task.Status,
				task.Description,
				task.UpdatedAt.Format("2006-01-02 15:04:05"),
			)
		}

	default:
		printUsage()
		return fmt.Errorf("unknown command %q", args[0])
	}

	return nil
}

func parseID(arg string) (int, error) {
	id, err := strconv.Atoi(arg)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("invalid task ID %q: must be a positive integer", arg)
	}
	return id, nil
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  task-cli add \"<description>\"")
	fmt.Println("  task-cli update <id> \"<description>\"")
	fmt.Println("  task-cli delete <id>")
	fmt.Println("  task-cli mark-in-progress <id>")
	fmt.Println("  task-cli mark-done <id>")
	fmt.Println("  task-cli list [todo|in-progress|done]")
}
