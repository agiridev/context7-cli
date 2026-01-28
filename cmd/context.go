package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/context7/internal/auth"
	"github.com/user/context7/internal/output"
)

var contextCmd = &cobra.Command{
	Use:   "context",
	Short: "Get documentation context for a library",
	Long: `Get documentation context for a specific library.

For best results, use a versioned library ID. Run 'context7 library' first
to find available versions, then append the version to the library ID:
  context7 context -l "/facebook/react/v18.2.0" -q "useEffect"

This ensures documentation matches your project's actual dependency versions.`,
	Example: `  # Basic usage
  context7 context -l "/facebook/react" -q "useEffect"
  
  # With version pinning (recommended)
  context7 context -l "/facebook/react/v18.2.0" -q "useEffect"
  
  # JSON output for scripting
  context7 context -l "/vercel/next.js/v15.1.8" -q "app router" -f json
  
  # Styled output
  context7 context -l "/vuejs/vue" -q "composition api" -f toon`,
	RunE: runContextCommand,
}

var (
	contextLibraryId string
	contextQuery     string
	contextFormat    string
)

func init() {
	rootCmd.AddCommand(contextCmd)

	contextCmd.Flags().StringVarP(&contextLibraryId, "libraryId", "l", "",
		"Library ID (e.g., /facebook/react or /facebook/react/v18.2.0) (required)")
	contextCmd.Flags().StringVarP(&contextQuery, "query", "q", "",
		"Your question or task (required)")

	contextCmd.Flags().StringVarP(&contextFormat, "format", "f", "markdown",
		"Output format: json, markdown, toon")
}

func runContextCommand(cmd *cobra.Command, args []string) error {
	if contextLibraryId == "" {
		return fmt.Errorf("required flag(s) \"libraryId\" not set")
	}

	if contextQuery == "" {
		return fmt.Errorf("required flag(s) \"query\" not set")
	}

	if !auth.IsAuthenticated() {
		return fmt.Errorf("Not authenticated. Use 'context7 auth set <key>' first")
	}

	apiKey, err := auth.LoadAPIKey()
	if err != nil {
		return fmt.Errorf("Failed to load API key: %w", err)
	}

	formatter, err := output.NewFormatter(contextFormat)
	if err != nil {
		return err
	}

	client := newAPIClient(apiKey)
	snippets, err := client.GetContext(contextLibraryId, contextQuery)
	if err != nil {
		return err
	}

	result := formatter.FormatContext(snippets)
	fmt.Fprint(cmd.OutOrStdout(), result)

	return nil
}
