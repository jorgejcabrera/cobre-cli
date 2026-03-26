package commands

import (
	"fmt"
	"os"

	"github.com/jorgecabrera/cobre-cli/cli/internal/usecase/queue"
	"github.com/jorgecabrera/cobre-cli/cli/internal/workspace"
	"github.com/spf13/cobra"
)

// NewQueueCommand returns the `cobre queue` command group.
func NewQueueCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "queue",
		Short: "Manage SQS queues",
	}

	cmd.AddCommand(newQueueCreateCommand())
	cmd.AddCommand(newQueueDeleteCommand())
	cmd.AddCommand(newQueueListCommand())

	return cmd
}

func newQueueCreateCommand() *cobra.Command {
	var fifo bool
	var dlq string

	cmd := &cobra.Command{
		Use:   "create <queue-name>",
		Short: "Create an SQS queue",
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

			uc := queue.NewProvisionUseCase(apiURL)
			wf, err := uc.CreateQueue(queue.CreateQueueRequest{
				Name:    args[0],
				IsFIFO:  fifo,
				DLQName: dlq,
				Team:    team,
			})
			if err != nil {
				return err
			}

			uiURL := os.Getenv("COBRE_TEMPORAL_UI_URL")
			if uiURL == "" {
				uiURL = "http://localhost:8088"
			}

			fmt.Printf("queue %q provisioning started\n", args[0])
			fmt.Printf("track workflow: %s/namespaces/default/workflows/%s/%s\n", uiURL, wf.WorkflowID, wf.RunID)
			return nil
		},
	}

	cmd.Flags().BoolVarP(&fifo, "fifo", "f", false, "Create a FIFO queue")
	cmd.Flags().StringVarP(&dlq, "dlq", "d", "", "Dead-letter queue name (optional)")

	return cmd
}

func newQueueDeleteCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "delete <queue-name>",
		Short: "Delete an SQS queue",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			apiURL := os.Getenv("COBRE_API_URL")
			if apiURL == "" {
				apiURL = "http://localhost:8080"
			}

			if err := queue.NewProvisionUseCase(apiURL).DeleteQueue(args[0]); err != nil {
				return err
			}

			fmt.Printf("queue %q deleted\n", args[0])
			return nil
		},
	}
}

func newQueueListCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List SQS queues",
		RunE: func(cmd *cobra.Command, args []string) error {
			apiURL := os.Getenv("COBRE_API_URL")
			if apiURL == "" {
				apiURL = "http://localhost:8080"
			}

			items, err := queue.NewProvisionUseCase(apiURL).ListQueues()
			if err != nil {
				return err
			}

			if len(items) == 0 {
				fmt.Println("no queues found")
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
