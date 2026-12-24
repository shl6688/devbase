// Package dao is the data access layer of the demo service.
package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
)

// ErrTaskNotFound is returned when no task matches the owner-scoped lookup.
var ErrTaskNotFound = errors.New("task not found")

// Task is one row of tasks.
type Task struct {
	ID          int64
	Title       string
	Description string
	Status      string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TaskFilter narrows a list query. Limit and Offset are applied after filtering.
type TaskFilter struct {
	Status string
	Query  string
	Limit  int
	Offset int
}

// TaskPatch carries the optional fields of an update; nil leaves the column alone.
type TaskPatch struct {
	Title       *string
	Description *string
	Status      *string
}

// TaskStats is the number of tasks per stored status.
type TaskStats struct {
	Total int64
	Todo  int64
	Doing int64
	Done  int64
}

// DAO reads and writes tasks.
type TaskDAO struct {
	db *sql.DB
}

// NewTaskDAO returns a task DAO backed by db.
func NewTaskDAO(db *sql.DB) *TaskDAO {
	return &TaskDAO{db: db}
}

// Create inserts a task.
func (d *TaskDAO) Create(ctx context.Context, title, description, status string) (Task, error) {
	now := time.Now().UTC().Truncate(time.Second)

	result, err := d.db.ExecContext(ctx, `
		INSERT INTO tasks (title, description, status, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?)`,
		title, description, status, now.Unix(), now.Unix())
	if err != nil {
		return Task{}, fmt.Errorf("insert task: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return Task{}, fmt.Errorf("insert task id: %w", err)
	}

	return Task{
		ID:          id,
		Title:       title,
		Description: description,
		Status:      status,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// Get returns the task with id.
func (d *TaskDAO) Get(ctx context.Context, id int64) (Task, error) {
	item, err := scanTask(d.db.QueryRowContext(ctx, `
		SELECT id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return Task{}, ErrTaskNotFound
	}
	if err != nil {
		return Task{}, fmt.Errorf("query task: %w", err)
	}

	return item, nil
}

// List returns one page of tasks together with the total number of matching
// rows before pagination.
func (d *TaskDAO) List(ctx context.Context, filter TaskFilter) ([]Task, int64, error) {
	where, args := taskWhere(filter)

	var total int64
	if err := d.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM tasks
		WHERE `+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count tasks: %w", err)
	}

	pageArgs := append(append([]any{}, args...), filter.Limit, filter.Offset)
	//nolint:gosec // G202: WHERE 由白名单字段拼装，值走 args 占位符
	rows, err := d.db.QueryContext(ctx, `
		SELECT id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE `+where+`
		ORDER BY id DESC
		LIMIT ? OFFSET ?`, pageArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("query tasks: %w", err)
	}
	defer rows.Close()

	items := make([]Task, 0, filter.Limit)
	for rows.Next() {
		item, err := scanTask(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan task: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate tasks: %w", err)
	}

	return items, total, nil
}

// TaskStats counts tasks per status in one read-only query. The status literals
// mirror the stored values written through Create and Update.
func (d *TaskDAO) TaskStats(ctx context.Context) (TaskStats, error) {
	var stats TaskStats
	if err := d.db.QueryRowContext(ctx, `
		SELECT COUNT(*),
			COALESCE(SUM(status = 'todo'), 0),
			COALESCE(SUM(status = 'doing'), 0),
			COALESCE(SUM(status = 'done'), 0)
		FROM tasks`).Scan(&stats.Total, &stats.Todo, &stats.Doing, &stats.Done); err != nil {
		return TaskStats{}, fmt.Errorf("count task stats: %w", err)
	}

	return stats, nil
}

// Update applies patch to the task and returns the stored row.
func (d *TaskDAO) Update(ctx context.Context, id int64, patch TaskPatch) (Task, error) {
	now := time.Now().UTC().Truncate(time.Second)
	sets := []string{"updated_at = ?"}
	args := []any{now.Unix()}

	if patch.Title != nil {
		sets = append(sets, "title = ?")
		args = append(args, *patch.Title)
	}
	if patch.Description != nil {
		sets = append(sets, "description = ?")
		args = append(args, *patch.Description)
	}
	if patch.Status != nil {
		sets = append(sets, "status = ?")
		args = append(args, *patch.Status)
	}

	args = append(args, id)
	//nolint:gosec // G202: SET 列名来自白名单字段，值走 args 占位符
	if _, err := d.db.ExecContext(ctx, `
		UPDATE tasks
		SET `+strings.Join(sets, ", ")+`
		WHERE id = ?`, args...); err != nil {
		return Task{}, fmt.Errorf("update task: %w", err)
	}

	return d.Get(ctx, id)
}

// Delete removes the task with id.
func (d *TaskDAO) Delete(ctx context.Context, id int64) error {
	result, err := d.db.ExecContext(ctx, `
		DELETE FROM tasks
		WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete task rows affected: %w", err)
	}
	if affected == 0 {
		return ErrTaskNotFound
	}

	return nil
}

// taskWhere builds the WHERE clause shared by count and page queries. A
// different escape character keeps LIKE portable across SQLite and MySQL
// string literals.
func taskWhere(filter TaskFilter) (string, []any) {
	conditions := []string{"1 = 1"}
	args := []any{}

	if filter.Status != "" {
		conditions = append(conditions, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.Query != "" {
		conditions = append(conditions, "title LIKE ? ESCAPE '!'")
		args = append(args, "%"+taskEscapeLike(filter.Query)+"%")
	}

	return strings.Join(conditions, " AND "), args
}

func taskEscapeLike(value string) string {
	return strings.NewReplacer("!", "!!", "%", "!%", "_", "!_").Replace(value)
}

// taskScanner is satisfied by both *sql.Row and *sql.Rows.
type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(row taskScanner) (Task, error) {
	var (
		item                 Task
		createdAt, updatedAt int64
	)
	if err := row.Scan(&item.ID, &item.Title, &item.Description, &item.Status, &createdAt, &updatedAt); err != nil {
		return Task{}, err
	}

	item.CreatedAt = time.Unix(createdAt, 0).UTC()
	item.UpdatedAt = time.Unix(updatedAt, 0).UTC()
	return item, nil
}
