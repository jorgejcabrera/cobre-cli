package commands

import (
	"fmt"
	"os"

	"github.com/jorgecabrera/cobre-cli/cli/internal/usecase/storage"
	"github.com/jorgecabrera/cobre-cli/cli/internal/workspace"
	"github.com/spf13/cobra"
)

// NewStorageCommand returns the `cobre storage` command group.
func NewStorageCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "storage",
		Short: "Manage S3 buckets",
	}

	cmd.AddCommand(newStorageCreateCommand())
	cmd.AddCommand(newStorageDeleteCommand())
	cmd.AddCommand(newStorageListCommand())

	return cmd
}

func newStorageCreateCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "create <bucket-name>",
		Short: "Create an S3 bucket",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			team, err := workspace.Get()
			if err != nil {
				return err
			}

			apiURL := os.Getenv("COBRE_API_URL")
			if apiURL == "" {
				apiURL = "http://localhost:8080"
			}

			uc := storage.NewProvisionUseCase(apiURL)
			wf, err := uc.CreateBucket(storage.CreateBucketRequest{
				Name: args[0],
				Team: team,
			})
			if err != nil {
				return err
			}

			uiURL := os.Getenv("COBRE_TEMPORAL_UI_URL")
			if uiURL == "" {
				uiURL = "http://localhost:8088"
			}

			fmt.Printf("bucket %q provisioning started\n", args[0])
			fmt.Printf("track workflow: %s/namespaces/default/workflows/%s/%s\n", uiURL, wf.WorkflowID, wf.RunID)
			return nil
		},
	}
}

func newStorageDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <bucket-name>",
		Short: "Delete an S3 bucket",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			apiURL := os.Getenv("COBRE_API_URL")
			if apiURL == "" {
				apiURL = "http://localhost:8080"
			}

			if err := storage.NewProvisionUseCase(apiURL).DeleteBucket(args[0]); err != nil {
				return err
			}

			fmt.Printf("bucket %q deleted\n", args[0])
			return nil
		},
	}
}

func newStorageListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List S3 buckets",
		RunE: func(cmd *cobra.Command, args []string) error {
			apiURL := os.Getenv("COBRE_API_URL")
			if apiURL == "" {
				apiURL = "http://localhost:8080"
			}

			items, err := storage.NewProvisionUseCase(apiURL).ListBuckets()
			if err != nil {
				return err
			}

			if len(items) == 0 {
				fmt.Println("no buckets found")
				return nil
			}

			fmt.Printf("%-30s %s\n", colorBold("NAME"), colorBold("TEAM"))
			for _, item := range items {
				fmt.Printf("%-30s %s\n", colorCyan(item.Name), colorDim(item.Team))
			}
			return nil
		},
	}
}
