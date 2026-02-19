package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	"github.com/leechael/manus-cli/internal/model"
)

const defaultBaseURL = "https://api.manus.ai/v1"

// APIError represents an HTTP error response from the API.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("API error %d: %s", e.StatusCode, e.Message)
}

// Client wraps HTTP calls to the Manus API.
type Client struct {
	token   string
	baseURL string
	http    *http.Client
}

// New creates a Client with the given API key.
func New(token string) *Client {
	return &Client{
		token:   token,
		baseURL: defaultBaseURL,
		http:    &http.Client{},
	}
}

// NewWithBaseURL creates a Client with a custom base URL (for testing).
func NewWithBaseURL(token, baseURL string) *Client {
	return &Client{
		token:   token,
		baseURL: baseURL,
		http:    &http.Client{},
	}
}

// --- Tasks ---

// ListTasksParams holds optional filters for listing tasks.
type ListTasksParams struct {
	After         string
	Limit         int
	Order         string
	OrderBy       string
	Query         string
	Status        []string
	CreatedAfter  int64
	CreatedBefore int64
	ProjectID     string
}

func (p ListTasksParams) encode() url.Values {
	v := url.Values{}
	if p.After != "" {
		v.Set("after", p.After)
	}
	if p.Limit > 0 {
		v.Set("limit", strconv.Itoa(p.Limit))
	}
	if p.Order != "" {
		v.Set("order", p.Order)
	}
	if p.OrderBy != "" {
		v.Set("orderBy", p.OrderBy)
	}
	if p.Query != "" {
		v.Set("query", p.Query)
	}
	for _, s := range p.Status {
		v.Add("status", s)
	}
	if p.CreatedAfter > 0 {
		v.Set("createdAfter", strconv.FormatInt(p.CreatedAfter, 10))
	}
	if p.CreatedBefore > 0 {
		v.Set("createdBefore", strconv.FormatInt(p.CreatedBefore, 10))
	}
	if p.ProjectID != "" {
		v.Set("project_id", p.ProjectID)
	}
	return v
}

func (c *Client) CreateTask(req model.CreateTaskRequest) (*model.CreateTaskResponse, error) {
	var result model.CreateTaskResponse
	if err := c.post("/tasks", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListTasks(params ListTasksParams) (*model.TaskListResponse, error) {
	u := "/tasks"
	if q := params.encode().Encode(); q != "" {
		u += "?" + q
	}
	var result model.TaskListResponse
	if err := c.get(u, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetTask(id string) (*model.Task, error) {
	var result model.Task
	if err := c.get("/tasks/"+id, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) UpdateTask(id string, req model.UpdateTaskRequest) (*model.CreateTaskResponse, error) {
	var result model.CreateTaskResponse
	if err := c.put("/tasks/"+id, req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteTask(id string) (*model.DeleteResponse, error) {
	var result model.DeleteResponse
	if err := c.del("/tasks/"+id, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// --- Projects ---

func (c *Client) CreateProject(req model.CreateProjectRequest) (*model.Project, error) {
	var result model.Project
	if err := c.post("/projects", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListProjects(limit int) (*model.ProjectListResponse, error) {
	u := "/projects"
	if limit > 0 {
		u += "?limit=" + strconv.Itoa(limit)
	}
	var result model.ProjectListResponse
	if err := c.get(u, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// --- Files ---

func (c *Client) CreateFile(req model.CreateFileRequest) (*model.FileCreateResponse, error) {
	var result model.FileCreateResponse
	if err := c.post("/files", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) ListFiles() (*model.FileListResponse, error) {
	var result model.FileListResponse
	if err := c.get("/files", &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) GetFile(id string) (*model.File, error) {
	var result model.File
	if err := c.get("/files/"+id, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteFile(id string) (*model.DeleteResponse, error) {
	var result model.DeleteResponse
	if err := c.del("/files/"+id, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// --- Webhooks ---

func (c *Client) CreateWebhook(req model.CreateWebhookRequest) (*model.CreateWebhookResponse, error) {
	var result model.CreateWebhookResponse
	if err := c.post("/webhooks", req, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

func (c *Client) DeleteWebhook(id string) error {
	req, err := http.NewRequest("DELETE", c.baseURL+"/webhooks/"+id, nil)
	if err != nil {
		return err
	}
	req.Header.Set("API_KEY", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return &APIError{StatusCode: resp.StatusCode, Message: string(body)}
	}

	return nil
}

// --- HTTP helpers ---

func (c *Client) get(path string, out interface{}) error {
	req, err := http.NewRequest("GET", c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("API_KEY", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return &APIError{StatusCode: resp.StatusCode, Message: string(body)}
	}

	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) post(path string, body interface{}, out interface{}) error {
	return c.doJSON("POST", path, body, out)
}

func (c *Client) put(path string, body interface{}, out interface{}) error {
	return c.doJSON("PUT", path, body, out)
}

func (c *Client) del(path string, out interface{}) error {
	req, err := http.NewRequest("DELETE", c.baseURL+path, nil)
	if err != nil {
		return err
	}
	req.Header.Set("API_KEY", c.token)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return &APIError{StatusCode: resp.StatusCode, Message: string(body)}
	}

	return json.NewDecoder(resp.Body).Decode(out)
}

func (c *Client) doJSON(method, path string, body interface{}, out interface{}) error {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	req, err := http.NewRequest(method, c.baseURL+path, bytes.NewReader(jsonBody))
	if err != nil {
		return err
	}
	req.Header.Set("API_KEY", c.token)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		respBody, _ := io.ReadAll(resp.Body)
		return &APIError{StatusCode: resp.StatusCode, Message: string(respBody)}
	}

	return json.NewDecoder(resp.Body).Decode(out)
}
