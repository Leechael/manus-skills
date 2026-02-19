package model

// Connector represents a connector from the public connectors API.
type Connector struct {
	UID         string `json:"uid"`
	Type        string `json:"type"`
	Name        string `json:"name"`
	IconURL     string `json:"iconUrl,omitempty"`
	IconURLDark string `json:"iconUrlDark,omitempty"`
	Brief       string `json:"brief"`
	Description string `json:"description"`
}

// ConnectorListResponse wraps the response from the public connectors API.
type ConnectorListResponse struct {
	Connectors []Connector `json:"connectors"`
	Total      int         `json:"total"`
}
