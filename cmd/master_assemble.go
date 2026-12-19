package main

import (
	"github.com/eduardo-works/go_writeit/pkg/assemble"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/spf13/cobra"
)

var masterAssembleCmd = &cobra.Command{
	Use:   "assemble <path>",
	Short: "Assemble the project into the master manuscript",
	Args:  cobra.ExactArgs(1),
	RunE:  runMasterAssemble,
}

func init() {
	masterCmd.AddCommand(masterAssembleCmd)
}

// runMasterAssemble assembles and saves the master manuscript.
func runMasterAssemble(cmd *cobra.Command, args []string) error {
	sqldb.Connect(args[0])

	return assemble.Assemble()
}
