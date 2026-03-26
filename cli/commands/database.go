package commands

import (
	"fmt"
	"os"

	"github.com/jorgecabrera/cobre-cli/cli/internal/usecase/database"
	"github.com/jorgecabrera/cobre-cli/cli/internal/workspace"
	"github.com/spf13/cobra"
)

func NewDatabaseCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "database",
		Short: "Manage databases",
	}

	cmd.AddCommand(newDatabaseCreateCommand())
	cmd.AddCommand(newDatabaseListCommand())
	cmd.AddCommand(newDatabaseDeleteCommand())

	return cmd
}

func newDatabaseCreateCommand() *cobra.Command {
	var partitionKey string

	cmd := &cobra.Command{
		Use:   "create <table-name>",
		Short: "Create a database",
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

			uc := database.NewProvisionUseCase(apiURL)
			wf, err := uc.CreateDatabase(database.CreateDatabaseRequest{
				Name:         args[0],
				PartitionKey: partitionKey,
				Team:         team,
			})
			if err != nil {
				return err
			}

			uiURL := os.Getenv("COBRE_TEMPORAL_UI_URL")
			if uiURL == "" {
				uiURL = "http://localhost:8088"
			}

			fmt.Printf("database %q provisioning started\n", args[0])
			fmt.Printf("track workflow: %s/namespaces/default/workflows/%s/%s\n", uiURL, wf.WorkflowID, wf.RunID)
			return nil
		},
	}

	cmd.Flags().StringVar(&partitionKey, "partition-key", "id", "Partition key attribute name")

	return cmd
}

func newDatabaseListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List databases",
		RunE: func(cmd *cobra.Command, args []string) error {
			apiURL := os.Getenv("COBRE_API_URL")
			if apiURL == "" {
				apiURL = "http://localhost:8080"
			}

			items, err := database.NewProvisionUseCase(apiURL).ListDatabases()
			if err != nil {
				return err
			}

			if len(items) == 0 {
				fmt.Println("no databases found")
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

func newDatabaseDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <table-name>",
		Short: "Delete a database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			apiURL := os.Getenv("COBRE_API_URL")
			if apiURL == "" {
				apiURL = "http://localhost:8080"
			}

			if err := database.NewProvisionUseCase(apiURL).DeleteDatabase(args[0]); err != nil {
				return err
			}

			fmt.Printf("database %q deleted\n", args[0])
			return nil
		},
	}
}
