package model

// Project represents a project from the API response.
type Project struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Instruction string    `json:"instruction,omitempty"`
	CreatedAt   Timestamp `json:"created_at"`
}

// ProjectListResponse wraps a list of projects.
type ProjectListResponse struct {
	Data []Project `json:"data"`
}

// CreateProjectRequest is used to create a new project.
type CreateProjectRequest struct {
	Name        string `json:"name"`
	Instruction string `json:"instruction,omitempty"`
}
