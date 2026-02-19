package cmd

import (
	"strconv"

	"github.com/leechael/manus-cli/internal/client"
	"github.com/leechael/manus-cli/internal/model"
	"github.com/spf13/cobra"
)

// newTaskCmd keeps "task" as a namespace grouping all task subcommands.
func newTaskCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "task",
		Short: "Manage tasks (alias: send, reply, ls, get, head, tail, update, delete)",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(buildSendCmd("create"))
	cmd.AddCommand(buildListCmd("list"))
	cmd.AddCommand(buildGetCmd("get"))
	cmd.AddCommand(buildHeadCmd("head"))
	cmd.AddCommand(buildTailCmd("tail"))
	cmd.AddCommand(buildUpdateCmd("update"))
	cmd.AddCommand(buildDeleteCmd("delete"))

	return cmd
}

// --- Top-level command constructors ---

func newSendCmd() *cobra.Command  { return buildSendCmd("send") }
func newReplyCmd() *cobra.Command { return buildReplyCmd() }
func newLsCmd() *cobra.Command    { return buildListCmd("ls") }
func newGetCmd() *cobra.Command   { return buildGetCmd("get") }
func newHeadCmd() *cobra.Command  { return buildHeadCmd("head") }
func newTailCmd() *cobra.Command  { return buildTailCmd("tail") }

// --- Builders ---

func buildSendCmd(use string) *cobra.Command {
	var req model.CreateTaskRequest

	cmd := &cobra.Command{
		Use:   use + " <prompt>",
		Short: "Create a new task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req.Prompt = args[0]

			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			if len(req.Connectors) > 0 {
				cc := getConnectorsClient()
				resolved, err := cc.ResolveConnectorNames(req.Connectors)
				if err != nil {
					return err
				}
				req.Connectors = resolved
			}

			resp, err := c.CreateTask(req)
			if err != nil {
				return err
			}

			f.Hint("Task created: %s", resp.TaskID)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&req.AgentProfile, "agent-profile", "manus-1.6", "Agent model: manus-1.6, manus-1.6-lite, manus-1.6-max")
	flags.StringVar(&req.TaskMode, "task-mode", "", "Execution mode: chat, adaptive, or agent")
	flags.StringSliceVar(&req.Connectors, "connectors", nil, "Connector names or UUIDs (e.g. gmail,similarweb)")
	flags.StringVar(&req.ProjectID, "project-id", "", "Associated project ID")
	flags.StringVar(&req.TaskID, "task-id", "", "Existing task ID for multi-turn conversations")
	flags.StringVar(&req.Locale, "locale", "", "Locale preference (e.g. en-US, zh-CN)")
	flags.BoolVar(&req.InteractiveMode, "interactive-mode", false, "Enable interactive mode for follow-up questions")
	flags.BoolVar(&req.HideInTaskList, "hide-in-task-list", false, "Hide task from webapp task list")
	flags.BoolVar(&req.CreateShareableLink, "create-shareable-link", false, "Make chat publicly accessible")

	return cmd
}

func buildReplyCmd() *cobra.Command {
	var connectors []string

	cmd := &cobra.Command{
		Use:   "reply <task-id> <message>",
		Short: "Continue a task conversation",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			req := model.CreateTaskRequest{
				Prompt: args[1],
				TaskID: args[0],
			}

			if len(connectors) > 0 {
				cc := getConnectorsClient()
				resolved, err := cc.ResolveConnectorNames(connectors)
				if err != nil {
					return err
				}
				req.Connectors = resolved
			}

			resp, err := c.CreateTask(req)
			if err != nil {
				return err
			}

			f.Hint("Reply sent: %s", resp.TaskID)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}

	cmd.Flags().StringSliceVar(&connectors, "connectors", nil, "Connector names or UUIDs")

	return cmd
}

func buildListCmd(use string) *cobra.Command {
	var params client.ListTasksParams

	cmd := &cobra.Command{
		Use:   use,
		Short: "List tasks",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			resp, err := c.ListTasks(params)
			if err != nil {
				return err
			}

			if err := f.Print(cmd.OutOrStdout(), resp); err != nil {
				return err
			}

			// Pagination hint on stderr.
			n := len(resp.Data)
			if resp.HasMore {
				f.Hint("Showing %d tasks (more available — use --after %s)", n, resp.LastID)
			} else if n > 0 {
				f.Hint("Showing %d tasks", n)
			}

			return nil
		},
	}

	if use == "list" {
		cmd.Aliases = []string{"ls"}
	}

	flags := cmd.Flags()
	flags.StringVar(&params.After, "after", "", "Cursor for pagination (last task ID from previous page)")
	flags.IntVar(&params.Limit, "limit", 0, "Max tasks to return (1-1000, default: 100)")
	flags.StringVar(&params.Order, "order", "", "Sort direction: asc or desc (default: desc)")
	flags.StringVar(&params.OrderBy, "order-by", "", "Sort field: created_at or updated_at")
	flags.StringVar(&params.Query, "query", "", "Search by title and body content")
	flags.StringSliceVar(&params.Status, "status", nil, "Filter by status: pending, running, completed, failed")
	flags.Int64Var(&params.CreatedAfter, "created-after", 0, "Filter tasks created after this Unix timestamp")
	flags.Int64Var(&params.CreatedBefore, "created-before", 0, "Filter tasks created before this Unix timestamp")
	flags.StringVar(&params.ProjectID, "project-id", "", "Filter by project ID")

	return cmd
}

func buildGetCmd(use string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <task-id>",
		Short: "Show full task conversation",
		Args:  cobra.ExactArgs(1),
		RunE:  runGetTask(0, 0),
	}
}

func buildHeadCmd(use string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " [-N] <task-id>",
		Short: "Show first N messages of a task (default 10)",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			n, taskID := parseCountAndID(args, 10)
			return runGetTask(n, 0)(cmd, []string{taskID})
		},
	}
}

func buildTailCmd(use string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " [-N] <task-id>",
		Short: "Show last N messages of a task (default 10)",
		Args:  cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			n, taskID := parseCountAndID(args, 10)
			return runGetTask(0, n)(cmd, []string{taskID})
		},
	}
}

// parseCountAndID extracts an optional leading count and the task ID.
// After preprocessing, "-5 <id>" arrives as ["5", "<id>"].
func parseCountAndID(args []string, defaultN int) (int, string) {
	if len(args) == 2 {
		if num, err := strconv.Atoi(args[0]); err == nil && num > 0 {
			return num, args[1]
		}
	}
	return defaultN, args[0]
}

// runGetTask returns a RunE that fetches a task and optionally slices output.
// headN > 0: show first N messages; tailN > 0: show last N messages.
func runGetTask(headN, tailN int) func(*cobra.Command, []string) error {
	return func(cmd *cobra.Command, args []string) error {
		c, err := getClient(cmd)
		if err != nil {
			return err
		}

		f, err := getFormatter(cmd)
		if err != nil {
			return err
		}

		resp, err := c.GetTask(args[0])
		if err != nil {
			return err
		}

		if headN > 0 && headN < len(resp.Output) {
			resp.Output = resp.Output[:headN]
		}
		if tailN > 0 && tailN < len(resp.Output) {
			resp.Output = resp.Output[len(resp.Output)-tailN:]
		}

		return f.Print(cmd.OutOrStdout(), resp)
	}
}

func buildUpdateCmd(use string) *cobra.Command {
	var req model.UpdateTaskRequest

	cmd := &cobra.Command{
		Use:   use + " <task-id>",
		Short: "Update a task's metadata",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			update := model.UpdateTaskRequest{}
			if cmd.Flags().Changed("title") {
				update.Title = req.Title
			}
			if cmd.Flags().Changed("enable-shared") {
				update.EnableShared = req.EnableShared
			}
			if cmd.Flags().Changed("enable-visible-in-task-list") {
				update.EnableVisibleInTaskList = req.EnableVisibleInTaskList
			}

			resp, err := c.UpdateTask(args[0], update)
			if err != nil {
				return err
			}

			f.Hint("Task updated: %s", resp.TaskID)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&req.Title, "title", "", "New title for the task")
	flags.BoolVar(&req.EnableShared, "enable-shared", false, "Enable public sharing")
	flags.BoolVar(&req.EnableVisibleInTaskList, "enable-visible-in-task-list", false, "Show task in task list")

	return cmd
}

func buildDeleteCmd(use string) *cobra.Command {
	return &cobra.Command{
		Use:   use + " <task-id>",
		Short: "Delete a task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			resp, err := c.DeleteTask(args[0])
			if err != nil {
				return err
			}

			f.Hint("Task deleted: %s", resp.ID)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}
}
