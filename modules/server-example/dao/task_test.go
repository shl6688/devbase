package dao

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func newTestDAO(t *testing.T) *TaskDAO {
	t.Helper()

	db, err := sql.Open("sqlite", "file:"+filepath.Join(t.TempDir(), "task.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close sqlite: %v", err)
		}
	})

	if _, err := db.ExecContext(context.Background(), `
		CREATE TABLE tasks (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			status TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`); err != nil {
		t.Fatalf("create schema: %v", err)
	}

	return NewTaskDAO(db)
}

func TestCreateGet(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()

	created, err := dao.Create(ctx, "first", "details", "todo")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.ID == 0 || created.Status != "todo" || created.CreatedAt.IsZero() {
		t.Fatalf("Create() = %+v, want a stored task", created)
	}

	got, err := dao.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got != created {
		t.Fatalf("Get() = %+v, want %+v", got, created)
	}
}

func TestListTaskFiltersAndPaginates(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()

	for _, title := range []string{"buy milk", "buy bread", "write demo"} {
		if _, err := dao.Create(ctx, title, "", "todo"); err != nil {
			t.Fatalf("Create(%q) error = %v", title, err)
		}
	}
	if _, err := dao.Create(ctx, "done task", "", "done"); err != nil {
		t.Fatalf("Create(done) error = %v", err)
	}

	items, total, err := dao.List(ctx, TaskFilter{Status: "todo", Query: "buy", Limit: 1, Offset: 0})
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if total != 2 || len(items) != 1 || items[0].Title != "buy bread" {
		t.Fatalf("List() = %+v total %d, want the newest matching task", items, total)
	}

	second, total, err := dao.List(ctx, TaskFilter{Status: "todo", Query: "buy", Limit: 1, Offset: 1})
	if err != nil {
		t.Fatalf("List() second page error = %v", err)
	}
	if total != 2 || len(second) != 1 || second[0].Title != "buy milk" {
		t.Fatalf("List() second page = %+v total %d, want the older matching task", second, total)
	}

	all, total, err := dao.List(ctx, TaskFilter{Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("List() all error = %v", err)
	}
	if total != 4 || len(all) != 4 {
		t.Fatalf("List() all = %d items total %d, want 4", len(all), total)
	}
}

func TestUpdateAndDelete(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()

	created, err := dao.Create(ctx, "first", "", "todo")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	title := "renamed"
	status := "doing"
	updated, err := dao.Update(ctx, created.ID, TaskPatch{Title: &title, Status: &status})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if updated.Title != "renamed" || updated.Status != "doing" || updated.Description != "" {
		t.Fatalf("Update() = %+v, want title/status changed and description kept", updated)
	}
	if updated.UpdatedAt.Before(created.UpdatedAt) {
		t.Fatalf("UpdatedAt = %v, want not before %v", updated.UpdatedAt, created.UpdatedAt)
	}

	if _, err := dao.Update(ctx, 999, TaskPatch{Title: &title}); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("Update() missing error = %v, want ErrTaskNotFound", err)
	}
	if err := dao.Delete(ctx, 999); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("Delete() missing error = %v, want ErrTaskNotFound", err)
	}
	if err := dao.Delete(ctx, created.ID); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}
	if _, err := dao.Get(ctx, created.ID); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("Get() after delete error = %v, want ErrTaskNotFound", err)
	}
}

func TestTaskStatsCountsByStatus(t *testing.T) {
	dao := newTestDAO(t)
	ctx := context.Background()

	empty, err := dao.TaskStats(ctx)
	if err != nil {
		t.Fatalf("TaskStats() on empty table error = %v", err)
	}
	if empty != (TaskStats{}) {
		t.Fatalf("TaskStats() on empty table = %+v, want zero counts", empty)
	}

	for _, status := range []string{"todo", "todo", "doing", "done"} {
		if _, err := dao.Create(ctx, "task", "", status); err != nil {
			t.Fatalf("Create(%q) error = %v", status, err)
		}
	}

	stats, err := dao.TaskStats(ctx)
	if err != nil {
		t.Fatalf("TaskStats() error = %v", err)
	}
	if stats.Total != 4 || stats.Todo != 2 || stats.Doing != 1 || stats.Done != 1 {
		t.Fatalf("TaskStats() = %+v, want total 4 with 2 todo / 1 doing / 1 done", stats)
	}
}
