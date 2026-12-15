package tasktracker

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
