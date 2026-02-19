package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leechael/manus-cli/internal/client"
	"github.com/leechael/manus-cli/internal/model"
)

func setupServer(t *testing.T, handler http.HandlerFunc) (*httptest.Server, *client.Client) {
	t.Helper()
	srv := httptest.NewServer(handler)
	c := client.NewWithBaseURL("test-api-key", srv.URL)
	return srv, c
}

func assertAuth(t *testing.T, r *http.Request) {
	t.Helper()
	if got := r.Header.Get("API_KEY"); got != "test-api-key" {
		t.Errorf("expected API_KEY header 'test-api-key', got '%s'", got)
	}
}

func TestListProjects(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		assertAuth(t, r)
		if r.URL.Path != "/projects" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != "GET" {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.ProjectListResponse{
			Data: []model.Project{
				{ID: "proj_1", Name: "Test Project", CreatedAt: "1700000000"},
			},
		})
	})
	defer srv.Close()

	resp, err := c.ListProjects(0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("expected 1 project, got %d", len(resp.Data))
	}
	if resp.Data[0].ID != "proj_1" {
		t.Errorf("expected project ID 'proj_1', got '%s'", resp.Data[0].ID)
	}
}

func TestCreateTask(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		assertAuth(t, r)
		if r.URL.Path != "/tasks" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != "POST" {
			t.Errorf("unexpected method: %s", r.Method)
		}

		var req model.CreateTaskRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Prompt != "test prompt" {
			t.Errorf("expected prompt 'test prompt', got '%s'", req.Prompt)
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.CreateTaskResponse{
			TaskID:    "task_abc",
			TaskTitle: "Test Task",
			TaskURL:   "https://manus.ai/tasks/task_abc",
		})
	})
	defer srv.Close()

	resp, err := c.CreateTask(model.CreateTaskRequest{Prompt: "test prompt"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.TaskID != "task_abc" {
		t.Errorf("expected task ID 'task_abc', got '%s'", resp.TaskID)
	}
}

func TestListTasks(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		assertAuth(t, r)
		if r.URL.Path != "/tasks" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if got := r.URL.Query().Get("limit"); got != "10" {
			t.Errorf("expected limit=10, got '%s'", got)
		}
		if got := r.URL.Query().Get("status"); got != "completed" {
			t.Errorf("expected status=completed, got '%s'", got)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.TaskListResponse{
			Object: "list",
			Data: []model.Task{
				{ID: "task_1", Status: "completed"},
			},
			HasMore: false,
		})
	})
	defer srv.Close()

	resp, err := c.ListTasks(client.ListTasksParams{
		Limit:  10,
		Status: []string{"completed"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resp.Data) != 1 {
		t.Fatalf("expected 1 task, got %d", len(resp.Data))
	}
}

func TestGetTask(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		assertAuth(t, r)
		if r.URL.Path != "/tasks/task_123" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.Task{
			ID:     "task_123",
			Status: "completed",
		})
	})
	defer srv.Close()

	resp, err := c.GetTask("task_123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.ID != "task_123" {
		t.Errorf("expected task ID 'task_123', got '%s'", resp.ID)
	}
}

func TestDeleteTask(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		assertAuth(t, r)
		if r.Method != "DELETE" {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.DeleteResponse{
			ID:      "task_123",
			Object:  "task.deleted",
			Deleted: true,
		})
	})
	defer srv.Close()

	resp, err := c.DeleteTask("task_123")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Deleted {
		t.Error("expected deleted=true")
	}
}

func TestCreateFile(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		assertAuth(t, r)
		if r.Method != "POST" {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.FileCreateResponse{
			ID:              "file_abc",
			Object:          "file",
			Filename:        "data.csv",
			Status:          "pending",
			UploadURL:       "https://s3.example.com/upload",
			UploadExpiresAt: "2024-01-01T00:00:00Z",
		})
	})
	defer srv.Close()

	resp, err := c.CreateFile(model.CreateFileRequest{Filename: "data.csv"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.UploadURL != "https://s3.example.com/upload" {
		t.Errorf("unexpected upload URL: %s", resp.UploadURL)
	}
}

func TestCreateWebhook(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		assertAuth(t, r)
		if r.Method != "POST" {
			t.Errorf("unexpected method: %s", r.Method)
		}
		var req model.CreateWebhookRequest
		json.NewDecoder(r.Body).Decode(&req)
		if req.Webhook.URL != "https://example.com/hook" {
			t.Errorf("unexpected webhook URL: %s", req.Webhook.URL)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.CreateWebhookResponse{
			WebhookID: "wh_abc",
		})
	})
	defer srv.Close()

	resp, err := c.CreateWebhook(model.CreateWebhookRequest{
		Webhook: model.WebhookURL{URL: "https://example.com/hook"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.WebhookID != "wh_abc" {
		t.Errorf("expected webhook ID 'wh_abc', got '%s'", resp.WebhookID)
	}
}

func TestAPIError(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error":"unauthorized"}`))
	})
	defer srv.Close()

	_, err := c.ListProjects(0)
	if err == nil {
		t.Fatal("expected error")
	}

	apiErr, ok := err.(*client.APIError)
	if !ok {
		t.Fatalf("expected *client.APIError, got %T", err)
	}
	if apiErr.StatusCode != 401 {
		t.Errorf("expected status 401, got %d", apiErr.StatusCode)
	}
}

func TestAPIErrorNotFound(t *testing.T) {
	srv, c := setupServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"not found"}`))
	})
	defer srv.Close()

	_, err := c.GetTask("nonexistent")
	if err == nil {
		t.Fatal("expected error")
	}

	apiErr, ok := err.(*client.APIError)
	if !ok {
		t.Fatalf("expected *client.APIError, got %T", err)
	}
	if apiErr.StatusCode != 404 {
		t.Errorf("expected status 404, got %d", apiErr.StatusCode)
	}
}
