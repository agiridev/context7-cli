package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/user/context7/internal/api"
	"github.com/user/context7/internal/auth"
	"github.com/user/context7/internal/output"
)

var newAPIClient = func(apiKey string) *api.Client {
	return api.NewClient(apiKey)
}

var libraryCmd = &cobra.Command{
	Use:   "library",
	Short: "Search for libraries",
	Long: `Search for libraries in the Context7 database.

The query parameter helps rank results by relevance to your specific task.
Results include library IDs that can be used with the 'context' command.

For best results, use a versioned library ID when retrieving context:
  context7 context -l "/facebook/react/v18.2.0" -q "your query"`,
	Example: `  # Search for React libraries
  context7 library -n "react" -q "state management"

  # Search with JSON output for scripting
  context7 library -n "nextjs" -q "routing" -f json

  # Search with styled output
  context7 library -n "vue" -q "composition api" -f toon`,
	RunE: runLibraryCommand,
}

var (
	libraryName   string
	libraryQuery  string
	libraryFormat string
)

func init() {
	rootCmd.AddCommand(libraryCmd)

	libraryCmd.Flags().StringVarP(&libraryName, "name", "n", "", "Library name to search for (required)")
	libraryCmd.Flags().StringVarP(&libraryQuery, "query", "q", "", "Your question or task for relevance ranking (required)")
	libraryCmd.MarkFlagRequired("name")
	libraryCmd.MarkFlagRequired("query")

	libraryCmd.Flags().StringVarP(&libraryFormat, "format", "f", "markdown", "Output format: json, markdown, toon")
}

func runLibraryCommand(cmd *cobra.Command, args []string) error {
	if libraryName == "" {
		return fmt.Errorf("required flag(s) \"name\" not set")
	}

	if libraryQuery == "" {
		return fmt.Errorf("required flag(s) \"query\" not set")
	}

	if !auth.IsAuthenticated() {
		return fmt.Errorf("Not authenticated. Use 'context7 auth set <key>' first")
	}

	apiKey, err := auth.LoadAPIKey()
	if err != nil {
		return fmt.Errorf("Failed to load API key: %w", err)
	}

	formatter, err := output.NewFormatter(libraryFormat)
	if err != nil {
		return err
	}

	client := newAPIClient(apiKey)
	libraries, err := client.SearchLibraries(libraryName, libraryQuery)
	if err != nil {
		return err
	}

	result := formatter.FormatLibraries(libraries)
	fmt.Fprint(cmd.OutOrStdout(), result)

	return nil
}
