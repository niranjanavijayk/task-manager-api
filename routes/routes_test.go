package routes

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"task-manager-api/models"
)

// do sends a fake request to the router and returns the recorded response.
func do(r *gin.Engine, method, url, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, url, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestCreateTask(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := SetupRouter()

	w := do(r, http.MethodPost, "/api/v1/tasks", `{"title":"Learn Gin","description":"Finish the assignment"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("want 201, got %d", w.Code)
	}

	var task models.Task
	json.Unmarshal(w.Body.Bytes(), &task)
	if task.ID != 1 || task.Title != "Learn Gin" || task.Completed {
		t.Fatalf("unexpected task: %+v", task)
	}
}

func TestCreateTaskValidation(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := SetupRouter()

	cases := map[string]string{
		"missing title":   `{"description":"no title"}`,
		"title too short": `{"title":"Hi"}`,
		"bad json":        `{"title":`,
	}
	for name, body := range cases {
		w := do(r, http.MethodPost, "/api/v1/tasks", body)
		if w.Code != http.StatusBadRequest {
			t.Errorf("%s: want 400, got %d", name, w.Code)
		}
	}
}

func TestGetAllAndGetByID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := SetupRouter()
	do(r, http.MethodPost, "/api/v1/tasks", `{"title":"First task"}`)
	do(r, http.MethodPost, "/api/v1/tasks", `{"title":"Second task"}`)

	w := do(r, http.MethodGet, "/api/v1/tasks", "")
	var list []models.Task
	json.Unmarshal(w.Body.Bytes(), &list)
	if w.Code != http.StatusOK || len(list) != 2 {
		t.Fatalf("want 200 and 2 tasks, got %d and %d", w.Code, len(list))
	}

	if w := do(r, http.MethodGet, "/api/v1/tasks/2", ""); w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d", w.Code)
	}
	if w := do(r, http.MethodGet, "/api/v1/tasks/99", ""); w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
	if w := do(r, http.MethodGet, "/api/v1/tasks/abc", ""); w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 for non-numeric id, got %d", w.Code)
	}
}

func TestUpdateTask(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := SetupRouter()
	do(r, http.MethodPost, "/api/v1/tasks", `{"title":"Old title"}`)

	w := do(r, http.MethodPut, "/api/v1/tasks/1", `{"title":"New title","description":"Updated","completed":true}`)
	var task models.Task
	json.Unmarshal(w.Body.Bytes(), &task)
	if w.Code != http.StatusOK || task.Title != "New title" || !task.Completed {
		t.Fatalf("unexpected result: %d %+v", w.Code, task)
	}

	if w := do(r, http.MethodPut, "/api/v1/tasks/1", `{"title":"No"}`); w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
	if w := do(r, http.MethodPut, "/api/v1/tasks/99", `{"title":"Valid title"}`); w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d", w.Code)
	}
}

func TestDeleteTask(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := SetupRouter()
	do(r, http.MethodPost, "/api/v1/tasks", `{"title":"Delete me"}`)

	if w := do(r, http.MethodDelete, "/api/v1/tasks/1", ""); w.Code != http.StatusNoContent {
		t.Fatalf("want 204, got %d", w.Code)
	}
	if w := do(r, http.MethodGet, "/api/v1/tasks/1", ""); w.Code != http.StatusNotFound {
		t.Fatalf("want 404 after delete, got %d", w.Code)
	}
	if w := do(r, http.MethodDelete, "/api/v1/tasks/1", ""); w.Code != http.StatusNotFound {
		t.Fatalf("want 404 on second delete, got %d", w.Code)
	}
}
