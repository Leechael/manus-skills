package cmd

import (
	"github.com/spf13/cobra"
)

func newStatusCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Check API connectivity and auth",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			resp, err := c.ListProjects(1)
			if err != nil {
				return err
			}

			f.Hint("API connection OK, %d project(s) found", len(resp.Data))
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}
}
