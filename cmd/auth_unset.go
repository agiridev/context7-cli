package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/context7/internal/auth"
)

var authUnsetCmd = &cobra.Command{
	Use:   "unset",
	Short: "Remove the stored API key",
	Long: `Remove the stored API key from the local configuration.

This will delete the auth.json file from ~/.local/share/context7/.
After running this command, you will need to run 'context7 auth set'
again to use authenticated API features.

Example:
  context7 auth unset`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !auth.IsAuthenticated() {
			fmt.Fprintln(cmd.OutOrStdout(), "No API key configured.")
			return nil
		}

		if err := auth.DeleteAPIKey(); err != nil {
			return fmt.Errorf("Failed to remove API key: %w", err)
		}

		fmt.Fprintln(cmd.OutOrStdout(), "API key removed successfully.")
		return nil
	},
}

func init() {
	authCmd.AddCommand(authUnsetCmd)
}
