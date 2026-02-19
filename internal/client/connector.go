package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/leechael/manus-cli/internal/model"
)

const defaultConnectorsURL = "https://api.manus.im/connectors.v1.ConnectorsPublicService/PublicListConnectors"

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// ConnectorsClient fetches connectors from the public API (no auth required).
type ConnectorsClient struct {
	url  string
	http *http.Client
}

// NewConnectorsClient creates a client for the public connectors API.
func NewConnectorsClient() *ConnectorsClient {
	return &ConnectorsClient{
		url:  defaultConnectorsURL,
		http: &http.Client{},
	}
}

// NewConnectorsClientWithURL creates a client with a custom URL (for testing).
func NewConnectorsClientWithURL(url string) *ConnectorsClient {
	return &ConnectorsClient{
		url:  url,
		http: &http.Client{},
	}
}

// ListConnectors fetches all connectors from the public API.
func (c *ConnectorsClient) ListConnectors() (*model.ConnectorListResponse, error) {
	body, _ := json.Marshal(map[string]int{"limit": 200})
	req, err := http.NewRequest("POST", c.url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("connectors API returned status %d", resp.StatusCode)
	}

	var result model.ConnectorListResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

// ResolveConnectorNames takes a list of names or UUIDs and resolves all
// readable names to UUIDs. Values that are already UUIDs are passed through.
func (c *ConnectorsClient) ResolveConnectorNames(inputs []string) ([]string, error) {
	// Check if resolution is needed.
	needResolve := false
	for _, v := range inputs {
		if !uuidPattern.MatchString(v) {
			needResolve = true
			break
		}
	}
	if !needResolve {
		return inputs, nil
	}

	resp, err := c.ListConnectors()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch connectors for name resolution: %w", err)
	}

	// Build case-insensitive lookup: lowercase name -> connector.
	lookup := make(map[string]model.Connector, len(resp.Connectors))
	for _, conn := range resp.Connectors {
		lookup[strings.ToLower(conn.Name)] = conn
	}

	resolved := make([]string, 0, len(inputs))
	for _, input := range inputs {
		if uuidPattern.MatchString(input) {
			resolved = append(resolved, input)
			continue
		}
		conn, ok := lookup[strings.ToLower(input)]
		if !ok {
			// Try partial match as fallback.
			var matches []model.Connector
			lower := strings.ToLower(input)
			for _, c := range resp.Connectors {
				if strings.Contains(strings.ToLower(c.Name), lower) {
					matches = append(matches, c)
				}
			}
			if len(matches) == 1 {
				resolved = append(resolved, matches[0].UID)
				continue
			}
			if len(matches) > 1 {
				names := make([]string, len(matches))
				for i, m := range matches {
					names[i] = m.Name
				}
				return nil, fmt.Errorf("ambiguous connector name %q, matches: %s", input, strings.Join(names, ", "))
			}
			return nil, fmt.Errorf("unknown connector %q, use 'manus-cli connector list' to see available connectors", input)
		}
		resolved = append(resolved, conn.UID)
	}
	return resolved, nil
}
