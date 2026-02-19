package cmd

import (
	"github.com/leechael/manus-cli/internal/model"
	"github.com/spf13/cobra"
)

func newWebhookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "webhook",
		Short: "Manage webhooks",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newWebhookCreateCmd())
	cmd.AddCommand(newWebhookDeleteCmd())

	return cmd
}

func newWebhookCreateCmd() *cobra.Command {
	var url string

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a webhook",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			req := model.CreateWebhookRequest{
				Webhook: model.WebhookURL{URL: url},
			}

			resp, err := c.CreateWebhook(req)
			if err != nil {
				return err
			}

			f.Hint("Webhook created: %s", resp.WebhookID)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}

	cmd.Flags().StringVar(&url, "url", "", "Webhook endpoint URL (required)")
	_ = cmd.MarkFlagRequired("url")

	return cmd
}

func newWebhookDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <webhook-id>",
		Short: "Delete a webhook",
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

			err = c.DeleteWebhook(args[0])
			if err != nil {
				return err
			}

			return f.PrintMessage(cmd.OutOrStdout(), "Webhook deleted")
		},
	}
}
