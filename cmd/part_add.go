package main

import (
	"github.com/eduardo-works/go_writeit/pkg/operations/paadd"

	"github.com/spf13/cobra"
)

var partAddCmd = &cobra.Command{
	Use:   "add <path>",
	Short: "Append a new part to the project",
	Args:  exactArgs(1),
	RunE:  runPartAdd,
}

func init() {
	partCmd.AddCommand(partAddCmd)
}

// runPartAdd appends a new part to the project.
func runPartAdd(_ *cobra.Command, args []string) error {
	if err := openDatabase(args[0]); err != nil {
		return err
	}

	return paadd.Add()
}
