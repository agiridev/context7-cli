package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/context7/internal/auth"
)

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Display current authentication status",
	Long: `Display the current authentication status.

Shows whether an API key is configured and displays a masked
version of the key (showing only the last 4 characters) for
verification purposes.

Example:
  context7 auth status
  # Output: Authenticated. API key: ****xxxx`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		if !auth.IsAuthenticated() {
			fmt.Fprintln(cmd.OutOrStdout(), "No API key configured. Use 'context7 auth set <key>' to authenticate.")
			return nil
		}

		maskedKey, err := auth.GetMaskedKey()
		if err != nil {
			return fmt.Errorf("Failed to read auth configuration: %w", err)
		}

		fmt.Fprintf(cmd.OutOrStdout(), "Authenticated. API key: %s\n", maskedKey)
		return nil
	},
}

func init() {
	authCmd.AddCommand(authStatusCmd)
}
