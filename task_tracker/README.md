# Task Tracker CLI

A simple command-line interface (CLI) application written in Go to track and manage tasks using a local JSON file (`tasks.json`), built using only the Go standard library.

Project URL: https://roadmap.sh/projects/task-tracker  
Repository: https://github.com/Souheil007/Golang_Projects

## Features

- Add, update, and delete tasks
- Mark tasks as `in-progress` or `done`
- List all tasks or filter by status (`todo`, `in-progress`, `done`)
- Persistent storage in `tasks.json` in the current working directory (automatically created if it does not exist)
- Zero external dependencies (Go standard library only)

## Project Structure

```text
task_tracker/
├── cmd/
│   └── task-cli/
│       └── main.go     # CLI entry point and argument parsing
├── task.go             # Task model, statuses, and CRUD operations
├── storage.go          # JSON file persistence (Load / Save)
├── task_test.go        # Unit tests
└── go.mod
```

## Requirements

- Go 1.21+ (project uses Go 1.25)

## Installation & Build

From the `task_tracker` directory:

```bash
# Install globally into $GOPATH/bin so you can run `task-cli` from anywhere
go install ./cmd/task-cli
```

Or build a local binary:

```bash
# Windows
go build -o task-cli.exe ./cmd/task-cli

# macOS / Linux
go build -o task-cli ./cmd/task-cli
```

## Usage

```bash
# Adding a new task
task-cli add "Buy groceries"
# Output: Task added successfully (ID: 1)

# Updating a task
task-cli update 1 "Buy groceries and cook dinner"

# Deleting a task
task-cli delete 1

# Marking a task as in progress or done
task-cli mark-in-progress 1
task-cli mark-done 1

# Listing all tasks
task-cli list

# Listing tasks by status
task-cli list todo
task-cli list in-progress
task-cli list done
```

## Task JSON Schema

Tasks are stored in `tasks.json` in the current directory:

```json
[
  {
    "id": 1,
    "description": "Buy groceries",
    "status": "todo",
    "createdAt": "2026-12-16T15:00:00Z",
    "updatedAt": "2026-12-16T15:00:00Z"
  }
]
```

## Running Tests

From the `task_tracker` directory:

```bash
go test -v ./...
```
