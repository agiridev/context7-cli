package cmd

import (
	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage API authentication",
	Long: `Manage API authentication for Context7.

The auth command allows you to set, check, and remove your API key.
Your API key is stored securely in ~/.local/share/context7/auth.json.

Get your API key at: https://context7.com/dashboard

Examples:
  # Set your API key
  context7 auth set ctx7sk_your_api_key_here

  # Check authentication status
  context7 auth status

  # Remove your API key
  context7 auth unset`,
}

func init() {
	rootCmd.AddCommand(authCmd)
}
