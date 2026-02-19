package client_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/leechael/manus-cli/internal/client"
	"github.com/leechael/manus-cli/internal/model"
)

func connectorServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.ConnectorListResponse{
			Total: 4,
			Connectors: []model.Connector{
				{UID: "9444d960-ab7e-450f-9cb9-b9467fb0adda", Name: "Gmail", Brief: "Manage emails"},
				{UID: "700c656f-b4a4-4e39-a886-a20782d99b6f", Name: "Similarweb", Brief: "Traffic data"},
				{UID: "001e6a99-5585-4b3e-b8cb-533fe24d7788", Name: "Slack", Brief: "Conversations"},
				{UID: "dd5abf31-7ad3-4c0b-9b9a-f0a576645baf", Name: "Google Calendar", Brief: "Scheduling"},
			},
		})
	}))
}

func TestListConnectors(t *testing.T) {
	srv := connectorServer(t)
	defer srv.Close()

	cc := client.NewConnectorsClientWithURL(srv.URL)
	resp, err := cc.ListConnectors()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Total != 4 {
		t.Errorf("expected 4 connectors, got %d", resp.Total)
	}
	if resp.Connectors[0].Name != "Gmail" {
		t.Errorf("expected first connector 'Gmail', got '%s'", resp.Connectors[0].Name)
	}
}

func TestResolveConnectorNames_ExactMatch(t *testing.T) {
	srv := connectorServer(t)
	defer srv.Close()

	cc := client.NewConnectorsClientWithURL(srv.URL)
	resolved, err := cc.ResolveConnectorNames([]string{"gmail", "Similarweb"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resolved) != 2 {
		t.Fatalf("expected 2 resolved, got %d", len(resolved))
	}
	if resolved[0] != "9444d960-ab7e-450f-9cb9-b9467fb0adda" {
		t.Errorf("expected Gmail UUID, got %s", resolved[0])
	}
	if resolved[1] != "700c656f-b4a4-4e39-a886-a20782d99b6f" {
		t.Errorf("expected Similarweb UUID, got %s", resolved[1])
	}
}

func TestResolveConnectorNames_UUID_Passthrough(t *testing.T) {
	srv := connectorServer(t)
	defer srv.Close()

	cc := client.NewConnectorsClientWithURL(srv.URL)
	uuid := "9444d960-ab7e-450f-9cb9-b9467fb0adda"
	resolved, err := cc.ResolveConnectorNames([]string{uuid})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved[0] != uuid {
		t.Errorf("expected UUID passthrough, got %s", resolved[0])
	}
}

func TestResolveConnectorNames_Mixed(t *testing.T) {
	srv := connectorServer(t)
	defer srv.Close()

	cc := client.NewConnectorsClientWithURL(srv.URL)
	resolved, err := cc.ResolveConnectorNames([]string{
		"gmail",
		"9444d960-ab7e-450f-9cb9-b9467fb0adda",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resolved) != 2 {
		t.Fatalf("expected 2, got %d", len(resolved))
	}
	// "gmail" resolved
	if resolved[0] != "9444d960-ab7e-450f-9cb9-b9467fb0adda" {
		t.Errorf("expected Gmail UUID, got %s", resolved[0])
	}
	// UUID passed through
	if resolved[1] != "9444d960-ab7e-450f-9cb9-b9467fb0adda" {
		t.Errorf("expected UUID passthrough, got %s", resolved[1])
	}
}

func TestResolveConnectorNames_PartialMatch(t *testing.T) {
	srv := connectorServer(t)
	defer srv.Close()

	cc := client.NewConnectorsClientWithURL(srv.URL)
	resolved, err := cc.ResolveConnectorNames([]string{"calendar"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resolved[0] != "dd5abf31-7ad3-4c0b-9b9a-f0a576645baf" {
		t.Errorf("expected Google Calendar UUID, got %s", resolved[0])
	}
}

func TestResolveConnectorNames_Unknown(t *testing.T) {
	srv := connectorServer(t)
	defer srv.Close()

	cc := client.NewConnectorsClientWithURL(srv.URL)
	_, err := cc.ResolveConnectorNames([]string{"nonexistent"})
	if err == nil {
		t.Fatal("expected error for unknown connector")
	}
}

func TestResolveConnectorNames_Ambiguous(t *testing.T) {
	srv := connectorServer(t)
	defer srv.Close()

	// "google" matches both "Gmail" ... no, it matches "Google Calendar" only.
	// Let's test with "l" which matches "Gmail", "Slack", "Google Calendar".
	cc := client.NewConnectorsClientWithURL(srv.URL)
	_, err := cc.ResolveConnectorNames([]string{"l"})
	if err == nil {
		t.Fatal("expected error for ambiguous connector name")
	}
}

func TestResolveConnectorNames_AllUUIDs_NoFetch(t *testing.T) {
	// If all inputs are UUIDs, no HTTP call should be made.
	// Use a server that would fail to verify.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("should not have made HTTP call when all inputs are UUIDs")
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv.Close()

	cc := client.NewConnectorsClientWithURL(srv.URL)
	resolved, err := cc.ResolveConnectorNames([]string{
		"9444d960-ab7e-450f-9cb9-b9467fb0adda",
		"700c656f-b4a4-4e39-a886-a20782d99b6f",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(resolved) != 2 {
		t.Fatalf("expected 2, got %d", len(resolved))
	}
}
