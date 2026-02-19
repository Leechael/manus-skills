package output_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/leechael/manus-cli/internal/model"
	"github.com/leechael/manus-cli/internal/output"
)

func TestFormatterJSON(t *testing.T) {
	f, err := output.New(true, false, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data := &model.Project{
		ID:   "proj_1",
		Name: "Test",
	}

	var buf bytes.Buffer
	if err := f.Print(&buf, data); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got model.Project
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if got.ID != "proj_1" {
		t.Errorf("expected ID 'proj_1', got '%s'", got.ID)
	}
}

func TestFormatterPlain(t *testing.T) {
	f, err := output.New(false, true, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data := &model.ProjectListResponse{
		Data: []model.Project{
			{ID: "proj_1", Name: "Test Project", Instruction: "Be concise"},
		},
	}

	var buf bytes.Buffer
	if err := f.Print(&buf, data); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "proj_1") {
		t.Errorf("expected output to contain 'proj_1', got '%s'", out)
	}
	if !strings.Contains(out, "Test Project") {
		t.Errorf("expected output to contain 'Test Project', got '%s'", out)
	}
	// Plain mode should NOT have headers
	if strings.Contains(out, "ID\t") {
		t.Errorf("plain mode should not have headers, got '%s'", out)
	}
}

func TestFormatterDefault(t *testing.T) {
	f, err := output.New(false, false, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data := &model.TaskListResponse{
		Object: "list",
		Data: []model.Task{
			{ID: "task_1", Status: "completed", Metadata: model.TaskMetadata{TaskTitle: "My Task"}},
		},
	}

	var buf bytes.Buffer
	if err := f.Print(&buf, data); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := buf.String()
	if !strings.Contains(out, "ID") {
		t.Errorf("default mode should have headers, got '%s'", out)
	}
	if !strings.Contains(out, "task_1") {
		t.Errorf("expected output to contain 'task_1', got '%s'", out)
	}
}

func TestFormatterJQ(t *testing.T) {
	f, err := output.New(true, false, ".data[0].id")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	data := &model.TaskListResponse{
		Object: "list",
		Data: []model.Task{
			{ID: "task_1", Status: "completed"},
		},
	}

	var buf bytes.Buffer
	if err := f.Print(&buf, data); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	out := strings.TrimSpace(buf.String())
	if out != `"task_1"` {
		t.Errorf("expected '\"task_1\"', got '%s'", out)
	}
}

func TestFormatterJQInvalid(t *testing.T) {
	_, err := output.New(true, false, "invalid[[[")
	if err == nil {
		t.Fatal("expected error for invalid jq expression")
	}
}

func TestFormatterPrintMessage(t *testing.T) {
	f, err := output.New(false, false, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var buf bytes.Buffer
	if err := f.PrintMessage(&buf, "done"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.TrimSpace(buf.String()) != "done" {
		t.Errorf("expected 'done', got '%s'", buf.String())
	}
}

func TestFormatterPrintMessageJSON(t *testing.T) {
	f, err := output.New(true, false, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var buf bytes.Buffer
	if err := f.PrintMessage(&buf, "done"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var got map[string]string
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if got["message"] != "done" {
		t.Errorf("expected message 'done', got '%s'", got["message"])
	}
}
