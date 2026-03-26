package commands

import (
	"fmt"

	"github.com/jorgecabrera/cobre-cli/cli/internal/workspace"
	"github.com/spf13/cobra"
)

// NewWorkspaceCommand returns the `cobre workspace` command.
func NewWorkspaceCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "workspace <team-name>",
		Short: "Set the active team workspace",
		Long:  "Persists the team name to ~/.cobre/workspace. All resources created after this will be tagged with team:<team-name>.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := workspace.Set(args[0]); err != nil {
				return err
			}
			fmt.Printf("workspace set to %q\n", args[0])
			return nil
		},
	}
}
