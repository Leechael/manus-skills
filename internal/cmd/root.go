package cmd

import (
	"errors"
	"fmt"
	"os"

	"github.com/leechael/manus-cli/internal/client"
	"github.com/leechael/manus-cli/internal/output"
	"github.com/spf13/cobra"
)

const (
	ExitOK       = 0
	ExitError    = 1
	ExitAuth     = 2
	ExitNotFound = 3
)

func NewRootCmd() *cobra.Command {
	var (
		token   string
		jsonOut bool
		plain   bool
		jqExpr  string
	)

	cmd := &cobra.Command{
		Use:   "manus-cli",
		Short: "CLI for Manus AI API",

		SilenceUsage:  true,
		SilenceErrors: true,

		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if jqExpr != "" && !jsonOut {
				return fmt.Errorf("--jq requires --json")
			}
			return nil
		},

		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	// Show help on unknown subcommands instead of silent failure.
	cmd.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		cmd.PrintErrln("Error:", err)
		cmd.PrintErrf("Run '%s --help' for usage.\n", cmd.CommandPath())
		return err
	})

	pf := cmd.PersistentFlags()
	pf.StringVar(&token, "token", "", "API key (overrides MANUS_API_KEY env var)")
	pf.BoolVar(&jsonOut, "json", false, "Output raw JSON")
	pf.BoolVar(&plain, "plain", false, "Output tab-separated plain text (no headers)")
	pf.StringVar(&jqExpr, "jq", "", "Filter JSON output with a jq expression (requires --json)")

	// Command groups for organized help output.
	cmd.AddGroup(
		&cobra.Group{ID: "task", Title: "Task Commands:"},
		&cobra.Group{ID: "resource", Title: "Resource Commands:"},
		&cobra.Group{ID: "util", Title: "Utility Commands:"},
	)

	addCmd := func(c *cobra.Command, group string) {
		c.GroupID = group
		cmd.AddCommand(c)
	}

	addCmd(newSendCmd(), "task")
	addCmd(newReplyCmd(), "task")
	addCmd(newLsCmd(), "task")
	addCmd(newGetCmd(), "task")
	addCmd(newHeadCmd(), "task")
	addCmd(newTailCmd(), "task")
	addCmd(newTaskCmd(), "task")

	addCmd(newProjectCmd(), "resource")
	addCmd(newFileCmd(), "resource")
	addCmd(newWebhookCmd(), "resource")
	addCmd(newConnectorsCmd(), "resource")

	addCmd(newStatusCmd(), "util")
	cmd.SetHelpCommandGroupID("util")
	cmd.SetCompletionCommandGroupID("util")

	return cmd
}

func getClient(cmd *cobra.Command) (*client.Client, error) {
	token, _ := cmd.Flags().GetString("token")
	if token == "" {
		token = os.Getenv("MANUS_API_KEY")
	}
	if token == "" {
		return nil, fmt.Errorf("missing API key: set --token or MANUS_API_KEY")
	}
	if baseURL := os.Getenv("MANUS_API_BASE_URL"); baseURL != "" {
		return client.NewWithBaseURL(token, baseURL), nil
	}
	return client.New(token), nil
}

func getFormatter(cmd *cobra.Command) (*output.Formatter, error) {
	jsonOut, _ := cmd.Flags().GetBool("json")
	plain, _ := cmd.Flags().GetBool("plain")
	jqExpr, _ := cmd.Flags().GetString("jq")
	return output.New(jsonOut, plain, jqExpr)
}

func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}

	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		switch {
		case apiErr.StatusCode == 401 || apiErr.StatusCode == 403:
			return ExitAuth
		case apiErr.StatusCode == 404:
			return ExitNotFound
		}
	}

	return ExitError
}
