# Golang Projects

A collection of Go practice projects.

## Projects

### Task Tracker CLI ([`task_tracker/`](./task_tracker))

A command-line interface (CLI) application written in Go to track and manage tasks using a local JSON file (`tasks.json`), built using only the Go standard library.

- Project URL: https://roadmap.sh/projects/task-tracker
- Details & Usage: [task_tracker/README.md](./task_tracker/README.md)

#### Quick Start

```bash
cd task_tracker
go install ./cmd/task-cli
task-cli add "Buy groceries"
task-cli list
```
