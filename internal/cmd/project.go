package cmd

import (
	"github.com/leechael/manus-cli/internal/model"
	"github.com/spf13/cobra"
)

func newProjectCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "project",
		Short: "Manage projects",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newProjectCreateCmd())
	cmd.AddCommand(newProjectListCmd())

	return cmd
}

func newProjectCreateCmd() *cobra.Command {
	var req model.CreateProjectRequest

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new project",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			resp, err := c.CreateProject(req)
			if err != nil {
				return err
			}

			f.Hint("Project created: %s", resp.ID)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}

	flags := cmd.Flags()
	flags.StringVar(&req.Name, "name", "", "Project name (required)")
	flags.StringVar(&req.Instruction, "instruction", "", "Default instruction for all tasks in this project")

	_ = cmd.MarkFlagRequired("name")

	return cmd
}

func newProjectListCmd() *cobra.Command {
	var limit int

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List projects",
		Aliases: []string{"ls"},
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			resp, err := c.ListProjects(limit)
			if err != nil {
				return err
			}

			return f.Print(cmd.OutOrStdout(), resp)
		},
	}

	cmd.Flags().IntVar(&limit, "limit", 0, "Maximum number of projects to return (1-1000, default: 100)")

	return cmd
}
