package main

import (
	"github.com/eduardo-works/go_writeit/pkg/assemble"
	"github.com/eduardo-works/go_writeit/pkg/pandoc"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/spf13/cobra"
)

var masterBuildCmd = &cobra.Command{
	Use:   "build <path>",
	Short: "Assemble and compile the master manuscript",
	Args:  cobra.ExactArgs(1),
	RunE:  runMasterBuild,
}

func init() {
	masterCmd.AddCommand(masterBuildCmd)
}

// runMasterBuild assembles and compiles the master manuscript.
func runMasterBuild(_ *cobra.Command, args []string) error {
	sqldb.Connect(args[0])

	if err := assemble.Assemble(); err != nil {
		return err
	}

	pdc, err := pandoc.New()
	if err != nil {
		return err
	}

	pdc.ProcessMaster()

	return nil
}
