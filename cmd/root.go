package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var Version = "dev"

var rootCmd = &cobra.Command{
	Use:   "context7",
	Short: "CLI for Context7 documentation retrieval API",
	Long: `context7 is a command-line interface for the Context7 API.

It allows you to search for libraries and retrieve documentation context
to enhance your development workflow with up-to-date library documentation.

Quick Start:
  1. Set your API key:     context7 auth set <your-api-key>
  2. Search for a library: context7 library -n "react" -q "hooks"
  3. Get documentation:    context7 context -l "/facebook/react" -q "useEffect"

For best results, use versioned library IDs:
  context7 context -l "/facebook/react/v18.2.0" -q "useEffect"

Get your API key at: https://context7.com/dashboard`,
	SilenceUsage: true,
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolP("help", "h", false, "Display help information")
	rootCmd.Version = Version
	rootCmd.SetVersionTemplate(`{{printf "context7 version %s\n" .Version}}`)

	rootCmd.SetHelpCommand(&cobra.Command{
		Use:   "help [command]",
		Short: "Help about any command",
		Long: `Help provides help for any command in the application.
Simply type context7 help [path to command] for full details.`,
		Run: func(c *cobra.Command, args []string) {
			cmd, _, e := c.Root().Find(args)
			if cmd == nil || e != nil {
				c.Printf("Unknown help topic %#q\n", args)
				c.Root().Usage()
			} else {
				cmd.InitDefaultHelpFlag()
				cmd.Help()
			}
		},
	})
}

func GetRootCmd() *cobra.Command {
	return rootCmd
}
