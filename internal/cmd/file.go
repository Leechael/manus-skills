package cmd

import (
	"github.com/leechael/manus-cli/internal/model"
	"github.com/spf13/cobra"
)

func newFileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "file",
		Short: "Manage files",
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}

	cmd.AddCommand(newFileCreateCmd())
	cmd.AddCommand(newFileListCmd())
	cmd.AddCommand(newFileGetCmd())
	cmd.AddCommand(newFileDeleteCmd())

	return cmd
}

func newFileCreateCmd() *cobra.Command {
	var req model.CreateFileRequest

	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a file record and get presigned upload URL",
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := getClient(cmd)
			if err != nil {
				return err
			}

			f, err := getFormatter(cmd)
			if err != nil {
				return err
			}

			resp, err := c.CreateFile(req)
			if err != nil {
				return err
			}

			f.Hint("File created: %s", resp.ID)
			f.Hint("Upload URL: %s", resp.UploadURL)
			f.Hint("Upload expires at: %s", resp.UploadExpiresAt)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}

	cmd.Flags().StringVar(&req.Filename, "filename", "", "Name of the file to upload (required)")
	_ = cmd.MarkFlagRequired("filename")

	return cmd
}

func newFileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List recent files",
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

			resp, err := c.ListFiles()
			if err != nil {
				return err
			}

			return f.Print(cmd.OutOrStdout(), resp)
		},
	}
}

func newFileGetCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "get <file-id>",
		Short: "Get file details",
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

			resp, err := c.GetFile(args[0])
			if err != nil {
				return err
			}

			return f.Print(cmd.OutOrStdout(), resp)
		},
	}
}

func newFileDeleteCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <file-id>",
		Short: "Delete a file",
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

			resp, err := c.DeleteFile(args[0])
			if err != nil {
				return err
			}

			f.Hint("File deleted: %s", resp.ID)
			return f.Print(cmd.OutOrStdout(), resp)
		},
	}
}
