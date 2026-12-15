package cmd

import "github.com/spf13/cobra"

// RootCommand returns the root of the Cobra command tree. It exists only so
// the docs generator (apps/gaia/tools/gen-docs) can walk the tree without
// calling Execute, which would run PersistentPreRunE and start the TUI.
func RootCommand() *cobra.Command {
	return rootCmd
}
