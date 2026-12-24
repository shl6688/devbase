package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/shl6688/devbase/modules/server-sdk/config"
	apperr "github.com/shl6688/devbase/modules/server-sdk/errors"
	taskapi "github.com/shl6688/devbase/modules/server/api/rest/task"
	serverpkg "github.com/shl6688/devbase/modules/server/server"
)

func newDemoApp(t *testing.T) *serverpkg.App {
	t.Helper()

	configuration := config.Config{
		DatabaseDSN: "file:" + filepath.Join(t.TempDir(), "demo.db"),
	}
	logger := slog.New(slog.DiscardHandler)

	if err := applyMigrations(context.Background(), configuration); err != nil {
		t.Fatalf("applyMigrations() error = %v", err)
	}

	application, err := serverpkg.New(serverpkg.Options{
		Name:   "devbase-demo-test",
		Logger: logger,
	})
	if err != nil {
		t.Fatalf("server.New() error = %v", err)
	}

	closeDemo, err := registerDemo(context.Background(), application, configuration, logger)
	if err != nil {
		t.Fatalf("registerDemo() error = %v", err)
	}
	t.Cleanup(func() {
		if err := closeDemo(); err != nil {
			t.Errorf("closeDemo() error = %v", err)
		}
	})

	return application
}

func doJSON(t *testing.T, app *serverpkg.App, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var payload []byte
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode body: %v", err)
		}
		payload = encoded
	}

	request := httptest.NewRequestWithContext(t.Context(), method, path, bytes.NewReader(payload))
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, request)
	return recorder
}

func errorCode(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()

	var response apperr.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode error response %q: %v", recorder.Body.String(), err)
	}

	return response.Error.Code
}

func TestDemoTaskFlow(t *testing.T) {
	app := newDemoApp(t)

	created := doJSON(t, app, http.MethodPost, "/api/tasks", taskapi.CreateTaskRequest{
		Title:       "  first task  ",
		Description: stringPointer("details"),
	})
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201; body = %s", created.Code, created.Body.String())
	}

	var first taskapi.Task
	if err := json.Unmarshal(created.Body.Bytes(), &first); err != nil {
		t.Fatalf("decode created task: %v", err)
	}
	if first.Title != "first task" || first.Status != taskapi.Todo || first.Description != "details" {
		t.Fatalf("created task = %+v, want trimmed todo task", first)
	}

	second := doJSON(t, app, http.MethodPost, "/api/tasks", taskapi.CreateTaskRequest{Title: "second task"})
	if second.Code != http.StatusCreated {
		t.Fatalf("second create status = %d, want 201", second.Code)
	}

	malformedLimit := doJSON(t, app, http.MethodGet, "/api/tasks?limit=abc", nil)
	if malformedLimit.Code != http.StatusBadRequest {
		t.Fatalf("malformed limit status = %d, want 400", malformedLimit.Code)
	}
	if code := errorCode(t, malformedLimit); code != apperr.CodeInvalidArgument {
		t.Fatalf("malformed limit error code = %q, want %q", code, apperr.CodeInvalidArgument)
	}

	outOfRangeLimit := doJSON(t, app, http.MethodGet, "/api/tasks?limit=101", nil)
	if outOfRangeLimit.Code != http.StatusBadRequest {
		t.Fatalf("out-of-range limit status = %d, want 400", outOfRangeLimit.Code)
	}

	listed := doJSON(t, app, http.MethodGet, "/api/tasks?status=todo&limit=1&offset=0", nil)
	if listed.Code != http.StatusOK {
		t.Fatalf("list status = %d, want 200; body = %s", listed.Code, listed.Body.String())
	}

	var page taskapi.TaskList
	if err := json.Unmarshal(listed.Body.Bytes(), &page); err != nil {
		t.Fatalf("decode task list: %v", err)
	}
	if page.Total != 2 || len(page.Items) != 1 || page.Items[0].Title != "second task" || page.Limit != 1 {
		t.Fatalf("task list = %+v, want newest-first page of 1 with total 2", page)
	}

	stats := doJSON(t, app, http.MethodGet, "/api/tasks/stats", nil)
	if stats.Code != http.StatusOK {
		t.Fatalf("stats status = %d, want 200; body = %s", stats.Code, stats.Body.String())
	}

	var counts taskapi.TaskStats
	if err := json.Unmarshal(stats.Body.Bytes(), &counts); err != nil {
		t.Fatalf("decode task stats: %v", err)
	}
	if counts.Total != 2 || counts.Todo != 2 || counts.Doing != 0 || counts.Done != 0 {
		t.Fatalf("task stats = %+v, want total 2 with 2 todo", counts)
	}

	invalidTransition := doJSON(t, app, http.MethodPatch, "/api/tasks/"+idString(first.Id), taskapi.UpdateTaskRequest{
		Status: statusPointer(taskapi.Done),
	})
	if invalidTransition.Code != http.StatusConflict {
		t.Fatalf("todo -> done status = %d, want 409; body = %s", invalidTransition.Code, invalidTransition.Body.String())
	}
	if code := errorCode(t, invalidTransition); code != apperr.CodeConflict {
		t.Fatalf("todo -> done error code = %q, want %q", code, apperr.CodeConflict)
	}

	updated := doJSON(t, app, http.MethodPatch, "/api/tasks/"+idString(first.Id), taskapi.UpdateTaskRequest{
		Status: statusPointer(taskapi.Doing),
		Title:  stringPointer("renamed task"),
	})
	if updated.Code != http.StatusOK {
		t.Fatalf("update status = %d, want 200; body = %s", updated.Code, updated.Body.String())
	}

	var updatedTask taskapi.Task
	if err := json.Unmarshal(updated.Body.Bytes(), &updatedTask); err != nil {
		t.Fatalf("decode updated task: %v", err)
	}
	if updatedTask.Title != "renamed task" || updatedTask.Status != taskapi.Doing || updatedTask.Description != "details" {
		t.Fatalf("updated task = %+v, want title/status changed and description kept", updatedTask)
	}

	stats = doJSON(t, app, http.MethodGet, "/api/tasks/stats", nil)
	if stats.Code != http.StatusOK {
		t.Fatalf("stats after update status = %d, want 200", stats.Code)
	}
	if err := json.Unmarshal(stats.Body.Bytes(), &counts); err != nil {
		t.Fatalf("decode task stats after update: %v", err)
	}
	if counts.Total != 2 || counts.Todo != 1 || counts.Doing != 1 || counts.Done != 0 {
		t.Fatalf("task stats after update = %+v, want total 2 with 1 todo / 1 doing", counts)
	}

	deleted := doJSON(t, app, http.MethodDelete, "/api/tasks/"+idString(first.Id), nil)
	if deleted.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", deleted.Code)
	}
	if got := doJSON(t, app, http.MethodGet, "/api/tasks/"+idString(first.Id), nil); got.Code != http.StatusNotFound {
		t.Fatalf("get after delete status = %d, want 404", got.Code)
	}
}

func TestDemoTaskRejectsMalformedID(t *testing.T) {
	app := newDemoApp(t)

	malformed := doJSON(t, app, http.MethodGet, "/api/tasks/not-a-number", nil)
	if malformed.Code != http.StatusBadRequest {
		t.Fatalf("malformed id status = %d, want 400", malformed.Code)
	}
	if code := errorCode(t, malformed); code != apperr.CodeInvalidArgument {
		t.Fatalf("malformed id error code = %q, want %q", code, apperr.CodeInvalidArgument)
	}
}

func idString(id int64) string {
	return strconv.FormatInt(id, 10)
}

func stringPointer(value string) *string {
	return &value
}

func statusPointer(value taskapi.TaskStatus) *taskapi.TaskStatus {
	return &value
}
