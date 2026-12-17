package main

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/importer"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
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

// runProjectImportNormalized resolves the project and imports
// its normalized manuscripts into the database.
func runProjectImportNormalized(_ *cobra.Command, args []string) error {
	rootFolder := ctypes.RootFolder(args[0])

	if err := rootFolder.Resolve(); err != nil {
		return err
	}

	sqldb.Connect(string(rootFolder))

	p, err := sqldb.GetProject()
	if err != nil {
		return err
	}

	if err := importer.ImportFromNormalized(p); err != nil {
		terminal.Error("Could not import files")
		return err
	}

	terminal.Success("Files imported")
	return nil
}
