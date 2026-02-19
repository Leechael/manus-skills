package cmd

import (
	"os"
	"strings"

	"github.com/leechael/manus-cli/internal/client"
	"github.com/spf13/cobra"
)

func newConnectorsCmd() *cobra.Command {
	var search string

	cmd := &cobra.Command{
		Use:   "connectors",
		Short: "List available connectors",
		RunE: func(cmd *cobra.Command, args []string) error {
			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			cc := getConnectorsClient()
			resp, err := cc.ListConnectors()
			if err != nil {
				return err
			}

			if search != "" {
				lower := strings.ToLower(search)
				filtered := resp.Connectors[:0]
				for _, c := range resp.Connectors {
					if strings.Contains(strings.ToLower(c.Name), lower) ||
						strings.Contains(strings.ToLower(c.Brief), lower) {
						filtered = append(filtered, c)
					}
				}
				resp.Connectors = filtered
				resp.Total = len(filtered)
			}

			f.Hint("Found %d connector(s)", resp.Total)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}

	cmd.Flags().StringVar(&search, "search", "", "Filter connectors by name or description")

	return cmd
}

func getConnectorsClient() *client.ConnectorsClient {
	if baseURL := os.Getenv("MANUS_CONNECTORS_URL"); baseURL != "" {
		return client.NewConnectorsClientWithURL(baseURL)
	}
	return client.NewConnectorsClient()
}
