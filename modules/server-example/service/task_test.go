package service

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"

	taskdao "github.com/shl6688/devbase/modules/server/dao"
)

func newTestService(t *testing.T) *TaskService {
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

	return NewTaskService(taskdao.NewTaskDAO(db))
}

func TestCreateValidatesAndTrims(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	if _, err := service.Create(ctx, "   ", ""); !errors.Is(err, ErrTaskInvalidTitle) {
		t.Fatalf("blank title error = %v, want ErrTaskInvalidTitle", err)
	}
	if _, err := service.Create(ctx, strings.Repeat("a", maxTaskTitleLength+1), ""); !errors.Is(err, ErrTaskInvalidTitle) {
		t.Fatalf("long title error = %v, want ErrTaskInvalidTitle", err)
	}
	if _, err := service.Create(ctx, "task", strings.Repeat("a", maxTaskDescriptionLength+1)); !errors.Is(err, ErrTaskInvalidDescription) {
		t.Fatalf("long description error = %v, want ErrTaskInvalidDescription", err)
	}

	created, err := service.Create(ctx, "  first task  ", "  details  ")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if created.Title != "first task" || created.Description != "details" || created.Status != TaskStatusTodo {
		t.Fatalf("Create() = %+v, want trimmed fields and todo status", created)
	}
}

func TestStatusTransitions(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	created, err := service.Create(ctx, "task", "")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	doing := TaskStatusDoing
	if _, err := service.Update(ctx, created.ID, TaskPatch{Status: &doing}); err != nil {
		t.Fatalf("todo -> doing error = %v", err)
	}

	done := TaskStatusDone
	updated, err := service.Update(ctx, created.ID, TaskPatch{Status: &done})
	if err != nil {
		t.Fatalf("doing -> done error = %v", err)
	}
	if updated.Status != TaskStatusDone {
		t.Fatalf("Status = %q, want done", updated.Status)
	}

	todo := TaskStatusTodo
	if _, err := service.Update(ctx, created.ID, TaskPatch{Status: &todo}); err != nil {
		t.Fatalf("done -> todo error = %v", err)
	}

	unknown := TaskStatus("blocked")
	if _, err := service.Update(ctx, created.ID, TaskPatch{Status: &unknown}); !errors.Is(err, ErrTaskInvalidStatus) {
		t.Fatalf("unknown status error = %v, want ErrTaskInvalidStatus", err)
	}

	if _, err := service.Update(ctx, created.ID, TaskPatch{Status: &done}); !errors.Is(err, ErrTaskInvalidTransition) {
		t.Fatalf("todo -> done error = %v, want ErrTaskInvalidTransition", err)
	}
}

func TestListValidatesFilter(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	if _, err := service.List(ctx, TaskListFilter{Limit: 0}); !errors.Is(err, ErrTaskInvalidLimit) {
		t.Fatalf("limit 0 error = %v, want ErrTaskInvalidLimit", err)
	}
	if _, err := service.List(ctx, TaskListFilter{Limit: 101}); !errors.Is(err, ErrTaskInvalidLimit) {
		t.Fatalf("limit 101 error = %v, want ErrTaskInvalidLimit", err)
	}
	if _, err := service.List(ctx, TaskListFilter{Limit: 10, Offset: -1}); !errors.Is(err, ErrTaskInvalidOffset) {
		t.Fatalf("negative offset error = %v, want ErrTaskInvalidOffset", err)
	}

	unknown := TaskStatus("blocked")
	if _, err := service.List(ctx, TaskListFilter{Limit: 10, Status: &unknown}); !errors.Is(err, ErrTaskInvalidStatus) {
		t.Fatalf("unknown status error = %v, want ErrTaskInvalidStatus", err)
	}
}

func TestGetAndDeleteMissing(t *testing.T) {
	service := newTestService(t)
	ctx := context.Background()

	if _, err := service.Get(ctx, 999); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("Get() missing error = %v, want ErrTaskNotFound", err)
	}
	if err := service.Delete(ctx, 999); !errors.Is(err, ErrTaskNotFound) {
		t.Fatalf("Delete() missing error = %v, want ErrTaskNotFound", err)
	}
}
