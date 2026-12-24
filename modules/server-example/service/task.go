// Package service applies the demo business rules.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	taskdao "github.com/shl6688/devbase/modules/server/dao"
)

// TaskStatus is the lifecycle state of a task.
type TaskStatus string

const (
	TaskStatusTodo  TaskStatus = "todo"
	TaskStatusDoing TaskStatus = "doing"
	TaskStatusDone  TaskStatus = "done"
)

var (
	// ErrTaskNotFound is returned when the task does not exist or belongs to
	// another user; the two cases are deliberately indistinguishable.
	ErrTaskNotFound = errors.New("task not found")

	// ErrTaskInvalidTitle is returned when the title is empty or too long.
	ErrTaskInvalidTitle = errors.New("title must be 1 to 200 characters")

	// ErrTaskInvalidDescription is returned when the description is too long.
	ErrTaskInvalidDescription = errors.New("description must be at most 2000 characters")

	// ErrTaskInvalidStatus is returned for an unknown status value.
	ErrTaskInvalidStatus = errors.New("status must be todo, doing or done")

	// ErrTaskInvalidTransition is returned when a status change is not allowed.
	ErrTaskInvalidTransition = errors.New("invalid status transition")

	// ErrTaskInvalidQuery is returned when the search term is too long.
	ErrTaskInvalidQuery = errors.New("q must be at most 100 characters")

	// ErrTaskInvalidLimit is returned when limit is out of range.
	ErrTaskInvalidLimit = errors.New("limit must be 1 to 100")

	// ErrTaskInvalidOffset is returned when offset is negative.
	ErrTaskInvalidOffset = errors.New("offset must not be negative")
)

const (
	maxTaskTitleLength       = 200
	maxTaskDescriptionLength = 2000
	maxTaskQueryLength       = 100
	maxTaskPageSize          = 100
)

// Task is the business representation of one task.
type Task struct {
	ID          int64
	Title       string
	Description string
	Status      TaskStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// TaskListFilter narrows a list request. Limit and Offset are already normalized by
// the transport layer.
type TaskListFilter struct {
	Status *TaskStatus
	Query  string
	Limit  int
	Offset int
}

// TaskPage is one page of tasks plus the unpaginated total.
type TaskPage struct {
	Items []Task
	Total int64
}

// TaskPatch carries the optional fields of an update; nil leaves the field alone.
type TaskPatch struct {
	Title       *string
	Description *string
	Status      *TaskStatus
}

// TaskService applies the task rules on top of the DAO.
type TaskService struct {
	tasks *taskdao.TaskDAO
}

// NewTaskService returns a task service backed by tasks.
func NewTaskService(tasks *taskdao.TaskDAO) *TaskService {
	return &TaskService{tasks: tasks}
}

// Create validates and stores a new task in the todo state.
func (s *TaskService) Create(ctx context.Context, title, description string) (Task, error) {
	normalizedTitle, err := normalizeTaskTitle(title)
	if err != nil {
		return Task{}, err
	}
	normalizedDescription, err := normalizeTaskDescription(description)
	if err != nil {
		return Task{}, err
	}

	item, err := s.tasks.Create(ctx, normalizedTitle, normalizedDescription, string(TaskStatusTodo))
	if err != nil {
		return Task{}, fmt.Errorf("create task: %w", err)
	}

	return taskFromDAO(item), nil
}

// Get returns the task with id owned by userID.
func (s *TaskService) Get(ctx context.Context, id int64) (Task, error) {
	item, err := s.tasks.Get(ctx, id)
	if errors.Is(err, taskdao.ErrTaskNotFound) {
		return Task{}, ErrTaskNotFound
	}
	if err != nil {
		return Task{}, fmt.Errorf("get task: %w", err)
	}

	return taskFromDAO(item), nil
}

// List validates the filter and returns one page owned by userID.
func (s *TaskService) List(ctx context.Context, filter TaskListFilter) (TaskPage, error) {
	normalized, err := normalizeTaskFilter(filter)
	if err != nil {
		return TaskPage{}, err
	}

	items, total, err := s.tasks.List(ctx, normalized)
	if err != nil {
		return TaskPage{}, fmt.Errorf("list tasks: %w", err)
	}

	page := TaskPage{Items: make([]Task, 0, len(items)), Total: total}
	for _, item := range items {
		page.Items = append(page.Items, taskFromDAO(item))
	}

	return page, nil
}

// Update validates the patch, enforces the status transition and stores it.
func (s *TaskService) Update(ctx context.Context, id int64, patch TaskPatch) (Task, error) {
	current, err := s.tasks.Get(ctx, id)
	if errors.Is(err, taskdao.ErrTaskNotFound) {
		return Task{}, ErrTaskNotFound
	}
	if err != nil {
		return Task{}, fmt.Errorf("get task: %w", err)
	}

	stored := taskdao.TaskPatch{}
	if patch.Title != nil {
		title, err := normalizeTaskTitle(*patch.Title)
		if err != nil {
			return Task{}, err
		}
		stored.Title = &title
	}
	if patch.Description != nil {
		description, err := normalizeTaskDescription(*patch.Description)
		if err != nil {
			return Task{}, err
		}
		stored.Description = &description
	}
	if patch.Status != nil {
		next := *patch.Status
		if !next.Valid() {
			return Task{}, ErrTaskInvalidStatus
		}
		if next != TaskStatus(current.Status) && !canTransitionTaskStatus(TaskStatus(current.Status), next) {
			return Task{}, fmt.Errorf("%w: %s -> %s", ErrTaskInvalidTransition, current.Status, next)
		}
		value := string(next)
		stored.Status = &value
	}

	item, err := s.tasks.Update(ctx, id, stored)
	if errors.Is(err, taskdao.ErrTaskNotFound) {
		return Task{}, ErrTaskNotFound
	}
	if err != nil {
		return Task{}, fmt.Errorf("update task: %w", err)
	}

	return taskFromDAO(item), nil
}

// Delete removes the task owned by userID.
func (s *TaskService) Delete(ctx context.Context, id int64) error {
	err := s.tasks.Delete(ctx, id)
	if errors.Is(err, taskdao.ErrTaskNotFound) {
		return ErrTaskNotFound
	}
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	return nil
}

// Valid reports whether s is one of the three known statuses.
func (s TaskStatus) Valid() bool {
	switch s {
	case TaskStatusTodo, TaskStatusDoing, TaskStatusDone:
		return true
	default:
		return false
	}
}

func canTransitionTaskStatus(from, to TaskStatus) bool {
	switch from {
	case TaskStatusTodo:
		return to == TaskStatusDoing
	case TaskStatusDoing:
		return to == TaskStatusDone
	case TaskStatusDone:
		return to == TaskStatusTodo
	default:
		return false
	}
}

func normalizeTaskFilter(filter TaskListFilter) (taskdao.TaskFilter, error) {
	if filter.Limit < 1 || filter.Limit > maxTaskPageSize {
		return taskdao.TaskFilter{}, ErrTaskInvalidLimit
	}
	if filter.Offset < 0 {
		return taskdao.TaskFilter{}, ErrTaskInvalidOffset
	}

	query := strings.TrimSpace(filter.Query)
	if utf8.RuneCountInString(query) > maxTaskQueryLength {
		return taskdao.TaskFilter{}, ErrTaskInvalidQuery
	}

	status := ""
	if filter.Status != nil {
		if !filter.Status.Valid() {
			return taskdao.TaskFilter{}, ErrTaskInvalidStatus
		}
		status = string(*filter.Status)
	}

	return taskdao.TaskFilter{
		Status: status,
		Query:  query,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	}, nil
}

func normalizeTaskTitle(raw string) (string, error) {
	title := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(title)
	if length < 1 || length > maxTaskTitleLength {
		return "", ErrTaskInvalidTitle
	}

	return title, nil
}

func normalizeTaskDescription(raw string) (string, error) {
	description := strings.TrimSpace(raw)
	if utf8.RuneCountInString(description) > maxTaskDescriptionLength {
		return "", ErrTaskInvalidDescription
	}

	return description, nil
}

func taskFromDAO(item taskdao.Task) Task {
	return Task{
		ID:          item.ID,
		Title:       item.Title,
		Description: item.Description,
		Status:      TaskStatus(item.Status),
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
