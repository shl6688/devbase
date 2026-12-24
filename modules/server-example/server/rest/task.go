// Package rest implements the HTTP handlers of the demo domains.
package rest

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	apperr "github.com/shl6688/devbase/modules/server-sdk/errors"
	"github.com/shl6688/devbase/modules/server-sdk/httpx"
	taskapi "github.com/shl6688/devbase/modules/server/api/rest/task"
	taskdao "github.com/shl6688/devbase/modules/server/dao"
	taskservice "github.com/shl6688/devbase/modules/server/service"
)

const defaultTaskLimit = 20

// TaskHandler implements the task API. It must be mounted behind auth.Middleware.
type TaskHandler struct {
	service *taskservice.TaskService
	tasks   *taskdao.TaskDAO
	logger  *slog.Logger
}

var _ taskapi.ServerInterface = (*TaskHandler)(nil)

// NewTaskHandler returns a task handler over service for writes and over tasks
// for the read-only aggregate. A nil logger defaults to slog.Default().
func NewTaskHandler(service *taskservice.TaskService, tasks *taskdao.TaskDAO, logger *slog.Logger) *TaskHandler {
	if logger == nil {
		logger = slog.Default()
	}

	return &TaskHandler{service: service, tasks: tasks, logger: logger}
}

// RegisterRoutes mounts /api/tasks.
func (h *TaskHandler) RegisterRoutes(router chi.Router) {
	taskapi.HandlerWithOptions(h, taskapi.ChiServerOptions{
		BaseRouter: router,
		ErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			var formatError *taskapi.InvalidParamFormatError
			if errors.As(err, &formatError) {
				httpx.WriteError(h.logger, w, apperr.InvalidArgument(formatError.ParamName, "invalid "+formatError.ParamName))
				return
			}

			httpx.WriteError(h.logger, w, apperr.InvalidArgument("query", "invalid query parameter"))
		},
	})
}

// CreateTask implements POST /api/tasks.
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var request taskapi.CreateTaskRequest
	if !httpx.DecodeJSON(h.logger, w, r, &request) {
		return
	}

	description := ""
	if request.Description != nil {
		description = *request.Description
	}

	item, err := h.service.Create(r.Context(), request.Title, description)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusCreated, toAPITask(item))
}

// ListTasks implements GET /api/tasks.
func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request, params taskapi.ListTasksParams) {
	filter := taskservice.TaskListFilter{Limit: defaultTaskLimit}
	if params.Limit != nil {
		filter.Limit = *params.Limit
	}
	if params.Offset != nil {
		filter.Offset = *params.Offset
	}
	if params.Q != nil {
		filter.Query = *params.Q
	}
	if params.Status != nil {
		status := taskservice.TaskStatus(*params.Status)
		filter.Status = &status
	}

	page, err := h.service.List(r.Context(), filter)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	items := make([]taskapi.Task, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, toAPITask(item))
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, taskapi.TaskList{
		Items:  items,
		Total:  page.Total,
		Limit:  filter.Limit,
		Offset: filter.Offset,
	})
}

// GetTask implements GET /api/tasks/{id}.
func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request, id int64) {
	item, err := h.service.Get(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, toAPITask(item))
}

// GetTaskStats implements GET /api/tasks/stats.
//
// The counts carry no business rule, so the handler reads them straight from
// the DAO: this is the read-only api -> dao path.
func (h *TaskHandler) GetTaskStats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.tasks.TaskStats(r.Context())
	if err != nil {
		httpx.WriteError(h.logger, w, apperr.InternalServerError(err))
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, taskapi.TaskStats{
		Total: stats.Total,
		Todo:  stats.Todo,
		Doing: stats.Doing,
		Done:  stats.Done,
	})
}

// UpdateTask implements PATCH /api/tasks/{id}.
func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request, id int64) {
	var request taskapi.UpdateTaskRequest
	if !httpx.DecodeJSON(h.logger, w, r, &request) {
		return
	}

	patch := taskservice.TaskPatch{Title: request.Title, Description: request.Description}
	if request.Status != nil {
		status := taskservice.TaskStatus(*request.Status)
		patch.Status = &status
	}

	item, err := h.service.Update(r.Context(), id, patch)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}

	httpx.WriteJSON(h.logger, w, http.StatusOK, toAPITask(item))
}

// DeleteTask implements DELETE /api/tasks/{id}.
func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request, id int64) {
	if err := h.service.Delete(r.Context(), id); err != nil {
		h.writeServiceError(w, err)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, taskservice.ErrTaskNotFound):
		httpx.WriteError(h.logger, w, apperr.NotFound("id", taskservice.ErrTaskNotFound.Error()))
	case errors.Is(err, taskservice.ErrTaskInvalidTitle):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("title", taskservice.ErrTaskInvalidTitle.Error()))
	case errors.Is(err, taskservice.ErrTaskInvalidDescription):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("description", taskservice.ErrTaskInvalidDescription.Error()))
	case errors.Is(err, taskservice.ErrTaskInvalidStatus):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("status", taskservice.ErrTaskInvalidStatus.Error()))
	case errors.Is(err, taskservice.ErrTaskInvalidTransition):
		httpx.WriteError(h.logger, w, apperr.Conflict("status", err.Error()))
	case errors.Is(err, taskservice.ErrTaskInvalidQuery):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("q", taskservice.ErrTaskInvalidQuery.Error()))
	case errors.Is(err, taskservice.ErrTaskInvalidLimit):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("limit", taskservice.ErrTaskInvalidLimit.Error()))
	case errors.Is(err, taskservice.ErrTaskInvalidOffset):
		httpx.WriteError(h.logger, w, apperr.InvalidArgument("offset", taskservice.ErrTaskInvalidOffset.Error()))
	default:
		httpx.WriteError(h.logger, w, apperr.InternalServerError(err))
	}
}

func toAPITask(item taskservice.Task) taskapi.Task {
	return taskapi.Task{
		Id:          item.ID,
		Title:       item.Title,
		Description: item.Description,
		Status:      taskapi.TaskStatus(item.Status),
		CreatedAt:   item.CreatedAt,
		UpdatedAt:   item.UpdatedAt,
	}
}
