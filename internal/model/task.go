package model

// Task represents a full task object from the API response.
type Task struct {
	ID                string       `json:"id"`
	Object            string       `json:"object"`
	CreatedAt         Timestamp    `json:"created_at"`
	UpdatedAt         Timestamp    `json:"updated_at"`
	Status            string       `json:"status"`
	Error             string       `json:"error,omitempty"`
	IncompleteDetails string       `json:"incomplete_details,omitempty"`
	Instructions      string       `json:"instructions,omitempty"`
	MaxOutputTokens   int          `json:"max_output_tokens,omitempty"`
	Model             string       `json:"model,omitempty"`
	Metadata          TaskMetadata `json:"metadata,omitempty"`
	Output            []TaskOutput `json:"output,omitempty"`
	Locale            string       `json:"locale,omitempty"`
	CreditUsage       int          `json:"credit_usage,omitempty"`
}

// TaskMetadata holds task metadata fields.
type TaskMetadata struct {
	TaskTitle string `json:"task_title,omitempty"`
	TaskURL   string `json:"task_url,omitempty"`
}

// TaskOutput represents a message in the task's conversation history.
type TaskOutput struct {
	ID      string          `json:"id"`
	Status  string          `json:"status"`
	Role    string          `json:"role"`
	Type    string          `json:"type"`
	Content []OutputContent `json:"content,omitempty"`
}

// OutputContent represents content within a task output message.
type OutputContent struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	FileURL  string `json:"fileUrl,omitempty"`
	FileName string `json:"fileName,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

// TaskListResponse wraps a paginated list of tasks.
type TaskListResponse struct {
	Object  string `json:"object"`
	Data    []Task `json:"data"`
	FirstID string `json:"first_id,omitempty"`
	LastID  string `json:"last_id,omitempty"`
	HasMore bool   `json:"has_more"`
}

// CreateTaskRequest is used to create a new task.
type CreateTaskRequest struct {
	Prompt              string   `json:"prompt"`
	AgentProfile        string   `json:"agentProfile,omitempty"`
	TaskMode            string   `json:"taskMode,omitempty"`
	Connectors          []string `json:"connectors,omitempty"`
	HideInTaskList      bool     `json:"hideInTaskList,omitempty"`
	CreateShareableLink bool     `json:"createShareableLink,omitempty"`
	TaskID              string   `json:"taskId,omitempty"`
	Locale              string   `json:"locale,omitempty"`
	ProjectID           string   `json:"projectId,omitempty"`
	InteractiveMode     bool     `json:"interactiveMode,omitempty"`
}

// CreateTaskResponse is the response from creating or updating a task.
type CreateTaskResponse struct {
	TaskID    string `json:"task_id"`
	TaskTitle string `json:"task_title"`
	TaskURL   string `json:"task_url"`
	ShareURL  string `json:"share_url,omitempty"`
}

// UpdateTaskRequest is used for updating task metadata.
type UpdateTaskRequest struct {
	Title                   string `json:"title,omitempty"`
	EnableShared            bool   `json:"enableShared,omitempty"`
	EnableVisibleInTaskList bool   `json:"enableVisibleInTaskList,omitempty"`
}
