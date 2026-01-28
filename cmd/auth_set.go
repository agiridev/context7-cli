package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/user/context7/internal/auth"
)

var authSetCmd = &cobra.Command{
	Use:   "set <api_key>",
	Short: "Set the API key for authentication",
	Long: `Set the API key for authenticating with the Context7 API.

Your API key should start with 'ctx7sk'. You can get an API key
from the Context7 dashboard at https://context7.com/dashboard.

The key is stored securely in ~/.local/share/context7/auth.json
with restricted file permissions (0600).

Example:
  context7 auth set ctx7sk_your_api_key_here`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		apiKey := args[0]

		if !strings.HasPrefix(apiKey, "ctx7sk") {
			fmt.Fprintln(cmd.OutOrStdout(), "Warning: API key does not start with 'ctx7sk'. This may not be a valid Context7 API key.")
		}

		if err := auth.SaveAPIKey(apiKey); err != nil {
			return fmt.Errorf("Failed to save API key: %w", err)
		}

		fmt.Fprintln(cmd.OutOrStdout(), "API key successfully saved.")
		return nil
	},
}

func init() {
	authCmd.AddCommand(authSetCmd)
}
