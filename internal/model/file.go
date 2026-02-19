package model

// File represents a file from the API response.
type File struct {
	ID        string `json:"id"`
	Object    string `json:"object"`
	Filename  string `json:"filename"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
}

// FileCreateResponse is the response from creating a file record.
type FileCreateResponse struct {
	ID              string `json:"id"`
	Object          string `json:"object"`
	Filename        string `json:"filename"`
	Status          string `json:"status"`
	UploadURL       string `json:"upload_url"`
	UploadExpiresAt string `json:"upload_expires_at"`
	CreatedAt       string `json:"created_at"`
}

// FileListResponse wraps a list of files.
type FileListResponse struct {
	Object string `json:"object"`
	Data   []File `json:"data"`
}

// CreateFileRequest is used to create a file record.
type CreateFileRequest struct {
	Filename string `json:"filename"`
}
