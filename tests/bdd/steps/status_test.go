//go:build bdd

package steps

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/leechael/manus-cli/internal/cmd"
	"github.com/leechael/manus-cli/internal/model"
)

func TestStatusSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(model.ProjectListResponse{
			Data: []model.Project{
				{ID: "proj_1", Name: "Test"},
			},
		})
	}))
	defer srv.Close()

	os.Setenv("MANUS_API_KEY", "test-key")
	defer os.Unsetenv("MANUS_API_KEY")
	os.Setenv("MANUS_API_BASE_URL", srv.URL)
	defer os.Unsetenv("MANUS_API_BASE_URL")

	rootCmd := cmd.NewRootCmd()
	rootCmd.SetArgs([]string{"status", "--json"})

	err := rootCmd.Execute()
	exitCode := cmd.ExitCode(err)
	if exitCode != 0 {
		t.Errorf("expected exit code 0, got %d (err: %v)", exitCode, err)
	}
}
