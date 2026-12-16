package tasktracker

import "testing"

func TestCreateTask(t *testing.T) {
	t.Run("creates tasks with incrementing IDs and todo status", func(t *testing.T) {
		store := TaskStore{}

		first := CreateTask(&store, "Buy groceries")
		second := CreateTask(&store, "Cook dinner")

		if len(store.tasks) != 2 {
			t.Fatalf("got %d tasks, want 2", len(store.tasks))
		}
		if first.Id != 1 || second.Id != 2 {
			t.Errorf("got IDs (%d, %d), want (1, 2)", first.Id, second.Id)
		}
		if first.Description != "Buy groceries" {
			t.Errorf("got description %q, want %q", first.Description, "Buy groceries")
		}
		if first.Status != StatusTodo {
			t.Errorf("got status %q, want %q", first.Status, StatusTodo)
		}
		if first.CreatedAt.IsZero() || !first.CreatedAt.Equal(first.UpdatedAt) {
			t.Errorf("expected CreatedAt (%v) and UpdatedAt (%v) to be set and equal", first.CreatedAt, first.UpdatedAt)
		}
	})

	t.Run("does not reuse deleted IDs", func(t *testing.T) {
		store := TaskStore{}
		CreateTask(&store, "First")
		CreateTask(&store, "Second")
		assertNoError(t, DeleteTask(&store, 1))

		third := CreateTask(&store, "Third")
		if third.Id != 3 {
			t.Errorf("got ID %d, want 3", third.Id)
		}
	})
}

func TestUpdateTask(t *testing.T) {
	t.Run("updates an existing task", func(t *testing.T) {
		store := TaskStore{}
		CreateTask(&store, "Buy groceries")

		updated, err := UpdateTask(&store, 1, "Buy groceries and cook dinner")
		assertNoError(t, err)

		if updated.Description != "Buy groceries and cook dinner" {
			t.Errorf("got %q, want %q", updated.Description, "Buy groceries and cook dinner")
		}
		if store.tasks[0].Description != "Buy groceries and cook dinner" {
			t.Errorf("store was not updated: got %q", store.tasks[0].Description)
		}
	})

	t.Run("returns error when task does not exist", func(t *testing.T) {
		store := TaskStore{}

		_, err := UpdateTask(&store, 99, "Does not exist")
		assertError(t, err)
	})
}

func TestDeleteTask(t *testing.T) {
	t.Run("deletes an existing task", func(t *testing.T) {
		store := TaskStore{}
		CreateTask(&store, "First")
		CreateTask(&store, "Second")

		err := DeleteTask(&store, 2)
		assertNoError(t, err)

		if len(store.tasks) != 1 || store.tasks[0].Id != 1 {
			t.Errorf("unexpected tasks after delete: %+v", store.tasks)
		}
	})

	t.Run("returns error when deleting a missing or already-deleted task", func(t *testing.T) {
		store := TaskStore{}
		CreateTask(&store, "First")
		assertNoError(t, DeleteTask(&store, 1))

		err := DeleteTask(&store, 1)
		assertError(t, err)
	})
}

func TestMarkTaskStatus(t *testing.T) {
	t.Run("marks a task as in-progress", func(t *testing.T) {
		store := TaskStore{}
		CreateTask(&store, "Buy groceries")

		err := MarkInProgress(&store, 1)
		assertNoError(t, err)

		if store.tasks[0].Status != StatusInProgress {
			t.Errorf("got status %q, want %q", store.tasks[0].Status, StatusInProgress)
		}
	})

	t.Run("marks a task as done", func(t *testing.T) {
		store := TaskStore{}
		CreateTask(&store, "Buy groceries")

		err := MarkDone(&store, 1)
		assertNoError(t, err)

		if store.tasks[0].Status != StatusDone {
			t.Errorf("got status %q, want %q", store.tasks[0].Status, StatusDone)
		}
	})

	t.Run("returns error when marking a non-existent task", func(t *testing.T) {
		store := TaskStore{}

		assertError(t, MarkInProgress(&store, 99))
		assertError(t, MarkDone(&store, 99))
	})
}

func TestListTasksByStatus(t *testing.T) {
	store := TaskStore{}
	CreateTask(&store, "Todo task")
	CreateTask(&store, "In progress task")
	CreateTask(&store, "Done task")
	assertNoError(t, MarkInProgress(&store, 2))
	assertNoError(t, MarkDone(&store, 3))

	t.Run("lists all tasks when status is empty", func(t *testing.T) {
		got := ListTasksByStatus(&store, "")
		if len(got) != 3 {
			t.Fatalf("got %d tasks, want 3", len(got))
		}
	})

	t.Run("filters tasks by todo", func(t *testing.T) {
		got := ListTasksByStatus(&store, StatusTodo)
		if len(got) != 1 || got[0].Id != 1 {
			t.Fatalf("got %+v, want only task 1", got)
		}
	})

	t.Run("filters tasks by in-progress", func(t *testing.T) {
		got := ListTasksByStatus(&store, StatusInProgress)
		if len(got) != 1 || got[0].Id != 2 {
			t.Fatalf("got %+v, want only task 2", got)
		}
	})

	t.Run("filters tasks by done", func(t *testing.T) {
		got := ListTasksByStatus(&store, StatusDone)
		if len(got) != 1 || got[0].Id != 3 {
			t.Fatalf("got %+v, want only task 3", got)
		}
	})
}
func TestMarshalAndUnmarshal(t *testing.T) {
	t.Run("testing marshal and unmarshal", func(t *testing.T) {
		store, err := NewTaskStore("data.json")
		if err != nil {
			t.Fatalf("We dont have a data json file %q", err)
		}

		store.Load()
		CreateTask(store, "Second")
		store.Save()

	})

}

func assertNoError(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}

func assertError(t testing.TB, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
}
