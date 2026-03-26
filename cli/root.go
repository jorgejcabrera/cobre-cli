package cli

import (
	"github.com/jorgecabrera/cobre-cli/cli/commands"
	"github.com/spf13/cobra"
)

// NewRootCommand builds the root cobra command and attaches all subcommands.
func NewRootCommand() *cobra.Command {
	root := &cobra.Command{
		Use:   "cobre",
		Short: "Cobre — infrastructure provisioning CLI",
		Long:  "Cobre provisions AWS infrastructure resources: databases, storage buckets, and message queues.",
	}

	root.AddCommand(commands.NewWorkspaceCommand())
	root.AddCommand(commands.NewDatabaseCommand())
	root.AddCommand(commands.NewStorageCommand())
	root.AddCommand(commands.NewQueueCommand())

	return root
}
