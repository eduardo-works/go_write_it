package main

import (
	"github.com/eduardo-works/go_writeit/pkg/importer"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/terminal"

	"github.com/spf13/cobra"
)

var projectImportNormalizedCmd = &cobra.Command{
	Use:   "import-normalized <path>",
	Short: "Import normalized manuscripts into the project database",
	Args:  exactArgs(1),
	RunE:  runProjectImportNormalized,
}

func init() {
	projectCmd.AddCommand(projectImportNormalizedCmd)
}

// runProjectImportNormalized imports normalized manuscripts
// into the project database.
func runProjectImportNormalized(_ *cobra.Command, args []string) error {
	if err := openDatabase(args[0]); err != nil {
		return err
	}

	p, err := resolver.Project()
	if err != nil {
		return err
	}

	if err := importer.ImportFromNormalized(*p); err != nil {
		terminal.Error("Could not import files.")
		return err
	}

	terminal.Success("Files imported.")

	return nil
}
