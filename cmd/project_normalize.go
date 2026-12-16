package main

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/normalizer"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"

	"github.com/spf13/cobra"
)

var projectNormalizeCmd = &cobra.Command{
	Use:   "normalize <path>",
	Short: "Normalize project part and manuscript filenames",
	Args:  exactArgs(1),
	RunE:  runProjectNormalize,
}

func init() {
	projectCmd.AddCommand(projectNormalizeCmd)
}

// runProjectNormalize resolves the project and normalizes
// its part and manuscript filenames.
func runProjectNormalize(_ *cobra.Command, args []string) error {
	rootFolder := ctypes.RootFolder(args[0])

	if err := rootFolder.Resolve(); err != nil {
		return err
	}

	sqldb.Connect(string(rootFolder))

	p, err := sqldb.GetProject()
	if err != nil {
		return err
	}

	return normalizer.Normalize(p)
}
