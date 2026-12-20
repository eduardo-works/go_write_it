package main

import (
	"github.com/eduardo-works/go_writeit/pkg/legacy"
	"github.com/spf13/cobra"
)

var projectImportLegacyCmd = &cobra.Command{
	Use:   "import-legacy <path> <source>",
	Short: "Import historical metadata from a legacy project file",
	Args:  exactArgs(2),
	RunE:  runProjectImportLegacy,
}

func init() {
	projectCmd.AddCommand(projectImportLegacyCmd)
}

// runProjectImportLegacy imports historical metadata
// into the current project database.
func runProjectImportLegacy(_ *cobra.Command, args []string) error {
	path := args[0]
	source := args[1]

	if err := openDatabase(path); err != nil {
		return err
	}

	return legacy.Process(source)
}
